"use client";

import { useState, useEffect } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { getGroupScripts, type GroupScriptsData } from "@/lib/api";
import { cn } from "@/lib/utils";
import {
  Card,
  CardHeader,
  CardContent,
  CardTitle,
  CardDescription,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";
import { Separator } from "@/components/ui/separator";
import { Copy, Check, AlertTriangle } from "lucide-react";

type ScriptTab = "create" | "verify" | "rollback";

const TABS: { key: ScriptTab; label: string; description: string }[] = [
  {
    key: "create",
    label: "Create Groups",
    description: "Creates Google Workspace groups for application access control.",
  },
  {
    key: "verify",
    label: "Verify Groups",
    description: "Checks that all required groups exist in Google Workspace.",
  },
  {
    key: "rollback",
    label: "Emergency Rollback",
    description:
      "Removes all members from access groups. Use only in emergencies.",
  },
];

export default function GroupScriptsPage() {
  const { user } = useAuth();
  const [data, setData] = useState<GroupScriptsData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<ScriptTab>("create");
  const [copied, setCopied] = useState<string | null>(null);

  useEffect(() => {
    async function load() {
      const resp = await getGroupScripts();
      if (resp.error) {
        setError(resp.error);
      } else if (resp.data) {
        setData(resp.data);
      }
      setLoading(false);
    }
    load();
  }, []);

  if (!user) return null;

  const copyToClipboard = async (text: string, label: string) => {
    await navigator.clipboard.writeText(text);
    setCopied(label);
    setTimeout(() => setCopied(null), 2000);
  };

  const activeScript = data?.scripts[activeTab] ?? "";
  const activeTabInfo = TABS.find((t) => t.key === activeTab)!;

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            Group Management Scripts
          </h1>
          <p className="text-sm text-slate-500">
            gcloud commands for managing Google Workspace access groups
            {data?.domain && (
              <span className="ml-1">({data.domain})</span>
            )}
          </p>
        </div>

        {loading && (
          <div className="flex items-center justify-center py-12">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600" />
          </div>
        )}

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
            {error}
          </div>
        )}

        {data && (
          <>
            {/* Groups summary */}
            {data.groups.length > 0 && (
              <Card>
                <CardHeader>
                  <CardTitle className="text-lg">
                    Configured Groups
                    <Badge variant="secondary" className="ml-2">
                      {data.groups.length}
                    </Badge>
                  </CardTitle>
                  <CardDescription>
                    Application roles mapped to Google Workspace groups
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Group Email</TableHead>
                        <TableHead>Application</TableHead>
                        <TableHead>Role</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {data.groups.map((g) => (
                        <TableRow key={g.email}>
                          <TableCell className="font-mono text-xs text-slate-800">
                            {g.email}
                          </TableCell>
                          <TableCell className="text-slate-700">
                            {g.app_name}
                          </TableCell>
                          <TableCell className="text-slate-700">
                            {g.role_name}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            )}

            {data.groups.length === 0 && (
              <Card>
                <CardContent className="pt-6 text-center py-8">
                  <p className="text-slate-500">
                    No group mappings configured yet. Add application-role to
                    Google group mappings to generate scripts.
                  </p>
                </CardContent>
              </Card>
            )}

            {/* Script tabs */}
            <Card>
              <CardHeader className="pb-3">
                <div className="flex items-center gap-1">
                  {TABS.map((tab) => (
                    <Button
                      key={tab.key}
                      variant={activeTab === tab.key ? "secondary" : "ghost"}
                      size="sm"
                      onClick={() => setActiveTab(tab.key)}
                      className={cn(
                        activeTab === tab.key &&
                          tab.key === "rollback" &&
                          "text-red-600"
                      )}
                    >
                      {tab.label}
                    </Button>
                  ))}
                </div>
              </CardHeader>
              <Separator />
              <CardContent className="pt-4">
                <div className="flex items-start justify-between mb-3">
                  <p className="text-sm text-slate-500">
                    {activeTabInfo.description}
                  </p>
                  <Button
                    variant="outline"
                    size="sm"
                    className="shrink-0 ml-4"
                    onClick={() =>
                      copyToClipboard(activeScript, activeTab)
                    }
                  >
                    {copied === activeTab ? (
                      <>
                        <Check className="h-3.5 w-3.5" />
                        Copied!
                      </>
                    ) : (
                      <>
                        <Copy className="h-3.5 w-3.5" />
                        Copy Script
                      </>
                    )}
                  </Button>
                </div>

                {activeTab === "rollback" && (
                  <div className="mb-3 flex items-start gap-2 px-3 py-2 bg-red-50 border border-red-200 rounded-md text-xs text-red-700">
                    <AlertTriangle className="h-4 w-4 shrink-0 mt-0.5" />
                    <span>
                      This script removes ALL members from the listed groups,
                      effectively revoking access for every user. Only use in
                      emergency situations.
                    </span>
                  </div>
                )}

                <pre className="bg-slate-900 text-slate-100 rounded-lg p-4 overflow-x-auto text-xs leading-relaxed font-mono">
                  {activeScript}
                </pre>
              </CardContent>
            </Card>

            {/* Individual command copy */}
            {data.groups.length > 0 && activeTab === "create" && (
              <Card>
                <CardHeader>
                  <CardTitle className="text-lg">
                    Individual Commands
                  </CardTitle>
                  <CardDescription>
                    Copy individual group creation commands.
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <div className="space-y-3">
                    {data.groups.map((g) => {
                      const cmd = `gcloud identity groups create "${g.email}" --display-name="${g.display_name}" --description="${g.description}" --labels="cloudidentity.googleapis.com/groups.discussion_forum"`;
                      return (
                        <Card
                          key={g.email}
                          className="flex items-center gap-3 p-3 shadow-none"
                        >
                          <div className="flex-1 min-w-0">
                            <p className="text-sm font-medium text-slate-900">
                              {g.display_name}
                            </p>
                            <p className="text-xs font-mono text-slate-500 truncate">
                              {g.email}
                            </p>
                          </div>
                          <Button
                            variant="outline"
                            size="sm"
                            className="shrink-0"
                            onClick={() => copyToClipboard(cmd, g.email)}
                          >
                            {copied === g.email ? (
                              <>
                                <Check className="h-3.5 w-3.5" />
                                Copied!
                              </>
                            ) : (
                              <>
                                <Copy className="h-3.5 w-3.5" />
                                Copy
                              </>
                            )}
                          </Button>
                        </Card>
                      );
                    })}
                  </div>
                </CardContent>
              </Card>
            )}
          </>
        )}
      </div>
    </ProtectedLayout>
  );
}
