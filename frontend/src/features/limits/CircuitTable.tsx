import { useQuery } from "@tanstack/react-query";
import { circuitsQuery } from "@/api/queries";
import type { Circuit } from "@/api/types";
import { CircuitText } from "@/components/CircuitText";
import { Cell, HeadCell, Table } from "@/components/Table";
import { formatRate } from "@/lib/format";

const nextTry = ({ state, retry_in_ms }: Circuit) => {
  if (state !== "open") return "Not needed";
  return retry_in_ms > 0 ? `In ${Math.ceil(retry_in_ms / 1000)} s` : "With the next request";
};

export function CircuitTable() {
  const { data: circuits = [] } = useQuery(circuitsQuery);
  return (
    <section>
      <h2 className="mb-4 text-[20px] tracking-[-0.2px]">Circuits</h2>
      {circuits.length === 0 ? (
        <p className="text-soft">No route uses a circuit.</p>
      ) : (
        <Table>
          <thead>
            <tr>
              <HeadCell>Route</HeadCell>
              <HeadCell>State</HeadCell>
              <HeadCell className="text-right">Recent requests</HeadCell>
              <HeadCell className="text-right">Failed</HeadCell>
              <HeadCell className="lg:pl-14">Next try</HeadCell>
            </tr>
          </thead>
          <tbody>
            {circuits.map((circuit) => (
              <tr key={circuit.route}>
                <Cell className="font-medium">{circuit.route}</Cell>
                <Cell>
                  <CircuitText state={circuit.state} />
                </Cell>
                <Cell className="text-right">{formatRate(circuit.events)}</Cell>
                <Cell className="text-right">{formatRate(circuit.failures)}</Cell>
                <Cell className="lg:pl-14">{nextTry(circuit)}</Cell>
              </tr>
            ))}
          </tbody>
        </Table>
      )}
    </section>
  );
}
