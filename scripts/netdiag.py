#!/usr/bin/env python3
"""Find the network layer that breaks a request: DNS, TCP, TLS or HTTP.

    scripts/netdiag.py https://example.com/health
    scripts/netdiag.py https://edgeflow.localhost:8443/ --ca deploy/compose/certs/ca.crt

Exit code: 0 all good, 1 DNS, 2 TCP, 3 TLS, 4 HTTP, 64 wrong usage.
"""
import argparse
import http.client
import socket
import ssl
import sys
import time
from urllib.parse import urlsplit

DNS, TCP, TLS, HTTP = 1, 2, 3, 4
WARN_DAYS = 14


class Failed(Exception):
    def __init__(self, code, hint):
        super().__init__(hint)
        self.code = code


def step(name, detail, started):
    print(f"ok    {name:<5}{detail} ({(time.monotonic() - started) * 1000:.0f} ms)")


def resolve(host, port):
    started = time.monotonic()
    try:
        found = socket.getaddrinfo(host, port, type=socket.SOCK_STREAM)
    except socket.gaierror as e:
        raise Failed(DNS, f"{host}: {e.strerror}. Check the name, the record and /etc/resolv.conf.")
    addresses = list(dict.fromkeys(info[4][0] for info in found))
    step("DNS", f"{host} -> {', '.join(addresses)}", started)
    return addresses


def connect(addresses, port, timeout):
    """Try every address, because one broken record is easy to miss."""
    working, errors = None, []
    for address in addresses:
        started = time.monotonic()
        try:
            sock = socket.create_connection((address, port), timeout)
        except ConnectionRefusedError:
            errors.append(f"{address}:{port} refused: the host is up, but nothing listens on the port.")
        except TimeoutError:
            errors.append(f"{address}:{port} timed out: a firewall or a wrong route usually drops the packets.")
        except OSError as e:
            errors.append(f"{address}:{port} {e.strerror}.")
        else:
            step("TCP", f"{address}:{port}", started)
            if working:
                sock.close()
            working = working or sock
    if not working:
        raise Failed(TCP, " ".join(errors))
    for error in errors:
        print(f"warn  TCP  {error}")
    return working


def handshake(sock, host, ca):
    started = time.monotonic()
    try:
        tls = ssl.create_default_context(cafile=ca).wrap_socket(sock, server_hostname=host)
    except ssl.SSLCertVerificationError as e:
        raise Failed(TLS, f"certificate rejected: {e.verify_message}.")
    except (ssl.SSLError, OSError) as e:
        raise Failed(TLS, f"handshake failed: {e}. Does this port speak TLS?")
    cert = tls.getpeercert()
    days = int((ssl.cert_time_to_seconds(cert["notAfter"]) - time.time()) // 86400)
    names = ", ".join(value for _, value in cert.get("subjectAltName", ()))
    step("TLS", f"{tls.version()}, certificate for {names}, {days} days left", started)
    if days < WARN_DAYS:
        print(f"warn  TLS  the certificate expires in {days} days")
    return tls


def request(sock, url, timeout):
    started = time.monotonic()
    conn = http.client.HTTPConnection(url.hostname, url.port, timeout=timeout)
    conn.sock = sock
    path = (url.path or "/") + (f"?{url.query}" if url.query else "")
    try:
        conn.request("GET", path, headers={"Host": url.netloc, "User-Agent": "netdiag"})
        response = conn.getresponse()
        response.read()
    except (OSError, http.client.HTTPException) as e:
        raise Failed(HTTP, f"no valid response: {type(e).__name__} {e}")
    if response.status >= 400:
        side = "the client request" if response.status < 500 else "the server or its backend"
        raise Failed(HTTP, f"{response.status} {response.reason}: look at {side}.")
    step("HTTP", f"{response.status} {response.reason}", started)


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("url")
    parser.add_argument("--ca", help="PEM file with the CA to trust")
    parser.add_argument("--connect", metavar="HOST", help="connect here instead of the host in the URL")
    parser.add_argument("--timeout", type=float, default=5)
    parser.error = lambda message: parser.exit(64, f"{message}\n")
    args = parser.parse_args()
    url = urlsplit(args.url)
    if url.scheme not in ("http", "https") or not url.hostname:
        parser.error("the URL must start with http:// or https://")
    port = url.port or (443 if url.scheme == "https" else 80)
    try:
        sock = connect(resolve(args.connect or url.hostname, port), port, args.timeout)
        if url.scheme == "https":
            sock = handshake(sock, url.hostname, args.ca)
        request(sock, url, args.timeout)
    except Failed as e:
        layer = {DNS: "DNS", TCP: "TCP", TLS: "TLS", HTTP: "HTTP"}[e.code]
        print(f"FAIL  {layer:<5}{e}")
        return e.code
    return 0


if __name__ == "__main__":
    sys.exit(main())
