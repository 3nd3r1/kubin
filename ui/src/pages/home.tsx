import { useState } from "react";

import { ArrowRight, Check, Copy } from "lucide-react";
import { Link } from "react-router";

import type { Problem } from "@/lib/pods";

import { PodStatus } from "@/components/common/status";

const EXAMPLE_SNAPSHOT_ID = "lzzaqohryjoyhxykkjigic5p";
const PUBLIC_HOST = "kubin.ender.fi";
const REPO_URL = "https://github.com/3nd3r1/kubin";
const SELF_HOSTING_URL = `${REPO_URL}/blob/main/docs/self-hosting.md`;
const INSTALL_CMD =
    "curl -fsSL https://raw.githubusercontent.com/3nd3r1/kubin/main/install.sh | sh";

// The first rows of the example snapshot's "pods need attention" table. The
// snapshot is pinned, so these stay true.
const EXAMPLE_PODS: {
    namespace: string;
    name: string;
    status: string;
    problem: Problem;
    ready: string;
    restarts: number;
}[] = [
    {
        namespace: "checkout",
        name: "api-5c7f5d5d55-fpddl",
        status: "Error",
        problem: "error",
        ready: "0/1",
        restarts: 2,
    },
    {
        namespace: "checkout",
        name: "worker-4trwh",
        status: "Error",
        problem: "error",
        ready: "0/1",
        restarts: 0,
    },
    {
        namespace: "checkout",
        name: "postgres-0",
        status: "Pending",
        problem: "warning",
        ready: "0/1",
        restarts: 0,
    },
    {
        namespace: "kube-system",
        name: "coredns-559f6c778d-65xb5",
        status: "Running",
        problem: "warning",
        ready: "1/1",
        restarts: 11,
    },
];
const EXAMPLE_POD_COUNT = 12;

const EXAMPLE_PATH = `/s/${EXAMPLE_SNAPSHOT_ID}`;

// On a self-hosted instance the example only exists on the public one.
function ExampleLink({
    className,
    children,
}: {
    className: string;
    children: React.ReactNode;
}) {
    if (window.location.hostname === PUBLIC_HOST) {
        return (
            <Link to={EXAMPLE_PATH} className={className}>
                {children}
            </Link>
        );
    }
    return (
        <a href={`https://${PUBLIC_HOST}${EXAMPLE_PATH}`} className={className}>
            {children}
        </a>
    );
}

export function HomePage() {
    const isPublic = window.location.hostname === PUBLIC_HOST;
    const createCmd = isPublic
        ? "kubin create"
        : `kubin create --server ${window.location.origin}`;

    return (
        <div className="space-y-20 py-10 sm:py-16">
            <section className="mx-auto max-w-3xl space-y-5 text-center">
                {/* Break for sense: wrap only between phrases. */}
                <h1 className="text-4xl font-bold tracking-tight sm:text-5xl">
                    <span className="inline-block">
                        Share a{" "}
                        <span className="whitespace-nowrap">
                            Kubernetes cluster
                        </span>
                    </span>{" "}
                    <span className="inline-block">as a link</span>
                </h1>
                <p className="text-muted-foreground mx-auto max-w-2xl text-lg text-pretty">
                    One command snapshots the cluster in your current kube
                    context. Anyone with the link can browse it as it was, with
                    no access to the cluster.
                </p>
                <div className="flex flex-col items-center gap-3 pt-3">
                    <ExampleLink className="bg-brand text-brand-foreground focus-visible:ring-ring/50 inline-flex h-11 items-center gap-2 rounded-md px-5 font-medium transition-colors outline-none hover:opacity-90 focus-visible:ring-[3px]">
                        Open the example snapshot
                        <ArrowRight className="size-4" aria-hidden />
                    </ExampleLink>
                    <a
                        href={REPO_URL}
                        className="text-muted-foreground hover:text-foreground text-sm underline-offset-4 hover:underline"
                    >
                        or read the source on GitHub
                    </a>
                </div>
            </section>

            <section aria-label="Preview of the example snapshot">
                <ExampleLink className="group bg-card hover:border-foreground/30 mx-auto block max-w-4xl overflow-hidden rounded-lg border text-left transition-colors">
                    <div className="bg-muted/50 flex items-center gap-3 border-b px-4 py-2.5 text-xs">
                        <span className="text-muted-foreground truncate font-mono">
                            {PUBLIC_HOST}
                            {EXAMPLE_PATH}
                        </span>
                        <span className="text-muted-foreground group-hover:text-foreground ml-auto inline-flex shrink-0 items-center gap-1">
                            Open
                            <ArrowRight className="size-3" aria-hidden />
                        </span>
                    </div>
                    <div className="space-y-4 p-4 sm:p-6">
                        <div>
                            <div className="font-semibold">kind-kubin-demo</div>
                            <div className="text-muted-foreground text-sm">
                                Kubernetes v1.37.0, a checkout app that fails to
                                start
                            </div>
                        </div>
                        <div className="space-y-2">
                            <div className="text-sm font-semibold">
                                {EXAMPLE_POD_COUNT} pods need attention
                            </div>
                            <div className="overflow-x-auto rounded-md border">
                                <table className="w-full text-sm">
                                    <thead className="text-muted-foreground text-left">
                                        <tr className="border-b">
                                            <th className="px-3 py-2 font-medium">
                                                Namespace
                                            </th>
                                            <th className="px-3 py-2 font-medium">
                                                Name
                                            </th>
                                            <th className="px-3 py-2 font-medium">
                                                Status
                                            </th>
                                            <th className="hidden px-3 py-2 font-medium sm:table-cell">
                                                Ready
                                            </th>
                                            <th className="hidden px-3 py-2 text-right font-medium sm:table-cell">
                                                Restarts
                                            </th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {EXAMPLE_PODS.map((p) => (
                                            <tr
                                                key={p.name}
                                                className={
                                                    p.problem === "error"
                                                        ? "border-b bg-red-500/5 last:border-0"
                                                        : "border-b bg-amber-500/5 last:border-0"
                                                }
                                            >
                                                <td className="text-muted-foreground px-3 py-2 font-mono">
                                                    {p.namespace}
                                                </td>
                                                <td className="px-3 py-2 font-mono">
                                                    {p.name}
                                                </td>
                                                <td className="px-3 py-2">
                                                    <PodStatus
                                                        status={p.status}
                                                        problem={p.problem}
                                                    />
                                                </td>
                                                <td className="hidden px-3 py-2 tabular-nums sm:table-cell">
                                                    {p.ready}
                                                </td>
                                                <td className="hidden px-3 py-2 text-right tabular-nums sm:table-cell">
                                                    {p.restarts}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                            <div className="text-muted-foreground text-sm">
                                and {EXAMPLE_POD_COUNT - EXAMPLE_PODS.length}{" "}
                                more, plus workloads, events, logs and YAML for
                                every resource
                            </div>
                        </div>
                    </div>
                </ExampleLink>
            </section>

            <section
                aria-labelledby="new-snapshot"
                className="mx-auto max-w-4xl space-y-6"
            >
                <h2
                    id="new-snapshot"
                    className="text-center text-2xl font-semibold tracking-tight"
                >
                    Make a snapshot
                </h2>
                <ol className="space-y-6">
                    <Step n={1} title="Install the CLI">
                        <Command cmd={INSTALL_CMD} />
                    </Step>
                    <Step n={2} title="Snapshot your current kube context">
                        <Command cmd={createCmd} />
                        <p className="text-muted-foreground text-sm">
                            It shows what it collected and asks before the first
                            upload. Secrets and env var values are never
                            collected; logs, container args and ConfigMaps are
                            uploaded as they are.
                        </p>
                    </Step>
                    <Step n={3} title="Send the link">
                        <p className="text-muted-foreground text-sm">
                            Put it in the ticket or the chat. It expires after 7
                            days by default, and{" "}
                            <code className="text-foreground font-mono">
                                kubin delete &lt;url&gt;
                            </code>{" "}
                            removes it sooner.
                        </p>
                    </Step>
                </ol>
                <p className="text-muted-foreground border-t pt-6 text-center text-sm">
                    Rather keep snapshots in-house? The server is one container
                    with SQLite.{" "}
                    <a
                        href={SELF_HOSTING_URL}
                        className="text-foreground underline underline-offset-4"
                    >
                        Self-hosting guide
                    </a>
                </p>
            </section>
        </div>
    );
}

function Step({
    n,
    title,
    children,
}: {
    n: number;
    title: string;
    children: React.ReactNode;
}) {
    return (
        <li className="grid grid-cols-[2rem_minmax(0,1fr)] gap-x-3 gap-y-2">
            <span
                className="text-brand pt-0.5 font-mono text-sm font-semibold"
                aria-hidden
            >
                0{n}
            </span>
            <h3 className="font-medium">{title}</h3>
            <div className="col-start-2 space-y-2">{children}</div>
        </li>
    );
}

function Command({ cmd }: { cmd: string }) {
    const [copied, setCopied] = useState(false);
    const copy = () => {
        navigator.clipboard
            .writeText(cmd)
            .then(() => {
                setCopied(true);
                setTimeout(() => setCopied(false), 1500);
            })
            .catch(() => {});
    };
    return (
        <div className="bg-muted flex items-center rounded-md">
            <pre className="min-w-0 flex-1 overflow-x-auto px-4 py-3 font-mono text-sm">
                <code>{cmd}</code>
            </pre>
            <button
                type="button"
                onClick={copy}
                className="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 mr-1.5 shrink-0 rounded-md p-2 outline-none focus-visible:ring-[3px]"
                aria-label={copied ? "Copied" : "Copy command"}
            >
                {copied ? (
                    <Check className="size-4" aria-hidden />
                ) : (
                    <Copy className="size-4" aria-hidden />
                )}
            </button>
        </div>
    );
}
