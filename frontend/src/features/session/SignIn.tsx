import { useQueryClient } from "@tanstack/react-query";
import { type SubmitEvent, useState } from "react";
import { Button } from "@/components/Button";
import { Sheet } from "@/components/Sheet";
import { readToken, saveToken } from "./token";

export function SignIn() {
  const client = useQueryClient();
  const [token, setToken] = useState("");
  const [refused, setRefused] = useState(readToken() !== "");

  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    saveToken(token.trim());
    setRefused(false);
    await client.resetQueries();
    setRefused(true);
  }

  return (
    <main className="mesh grid min-h-dvh place-items-center p-4">
      <Sheet className="w-full max-w-md p-8">
        <h1 className="text-[32px] leading-tight font-light tracking-[-0.8px]">EdgeFlow</h1>
        <p className="mt-2 text-soft">Enter the admin token of your gateway.</p>
        <form onSubmit={submit} className="mt-6 grid gap-4">
          <label className="grid gap-1.5 font-normal">
            Admin token
            <input
              type="password"
              autoComplete="current-password"
              required
              value={token}
              onChange={(event) => setToken(event.target.value)}
              className="rounded-md border border-field px-3 py-2"
            />
          </label>
          {refused && <p className="font-normal text-danger">The gateway refused this token.</p>}
          <Button type="submit">Sign in</Button>
        </form>
      </Sheet>
    </main>
  );
}
