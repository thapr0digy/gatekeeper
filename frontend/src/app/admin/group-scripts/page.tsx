"use client";

import { useState, useEffect } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { getGroupScripts, type GroupScriptsData } from "@/lib/api";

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
          <h1 className="text-2xl font-bold text-gray-900">
            Group Management Scripts
          </h1>
          <p className="text-gray-600">
            gcloud commands for managing Google Workspace access groups
            {data?.domain && (
              <span className="ml-1 text-gray-500">({data.domain})</span>
            )}
          </p>
        </div>

        {loading && (
          <div className="flex items-center justify-center py-12">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600" />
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
              <div className="card">
                <h2 className="text-lg font-semibold text-gray-900 mb-3">
                  Configured Groups ({data.groups.length})
                </h2>
                <div className="overflow-x-auto">
                  <table className="min-w-full text-sm">
                    <thead>
                      <tr className="border-b border-gray-200">
                        <th className="text-left py-2 pr-4 font-medium text-gray-500">
                          Group Email
                        </th>
                        <th className="text-left py-2 pr-4 font-medium text-gray-500">
                          Application
                        </th>
                        <th className="text-left py-2 font-medium text-gray-500">
                          Role
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      {data.groups.map((g) => (
                        <tr
                          key={g.email}
                          className="border-b border-gray-100 last:border-0"
                        >
                          <td className="py-2 pr-4 font-mono text-xs text-gray-800">
                            {g.email}
                          </td>
                          <td className="py-2 pr-4 text-gray-700">
                            {g.app_name}
                          </td>
                          <td className="py-2 text-gray-700">{g.role_name}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            )}

            {data.groups.length === 0 && (
              <div className="card text-center py-8">
                <p className="text-gray-500">
                  No group mappings configured yet. Add application-role to
                  Google group mappings to generate scripts.
                </p>
              </div>
            )}

            {/* Script tabs */}
            <div className="card p-0 overflow-hidden">
              <div className="border-b border-gray-200">
                <div className="flex">
                  {TABS.map((tab) => (
                    <button
                      key={tab.key}
                      onClick={() => setActiveTab(tab.key)}
                      className={`px-4 py-3 text-sm font-medium border-b-2 transition-colors ${
                        activeTab === tab.key
                          ? tab.key === "rollback"
                            ? "text-red-600 border-red-600 bg-red-50"
                            : "text-blue-600 border-blue-600 bg-blue-50"
                          : "text-gray-500 border-transparent hover:text-gray-700 hover:border-gray-300"
                      }`}
                    >
                      {tab.label}
                    </button>
                  ))}
                </div>
              </div>

              <div className="p-4">
                <div className="flex items-start justify-between mb-3">
                  <p className="text-sm text-gray-600">
                    {activeTabInfo.description}
                  </p>
                  <button
                    onClick={() =>
                      copyToClipboard(activeScript, activeTab)
                    }
                    className={`shrink-0 ml-4 px-3 py-1.5 text-xs font-medium rounded-md transition-colors ${
                      copied === activeTab
                        ? "bg-green-100 text-green-700"
                        : "bg-gray-100 text-gray-700 hover:bg-gray-200"
                    }`}
                  >
                    {copied === activeTab ? "Copied!" : "Copy Script"}
                  </button>
                </div>

                {activeTab === "rollback" && (
                  <div className="mb-3 px-3 py-2 bg-red-50 border border-red-200 rounded-md text-xs text-red-700">
                    This script removes ALL members from the listed groups,
                    effectively revoking access for every user. Only use in
                    emergency situations.
                  </div>
                )}

                <pre className="bg-gray-900 text-gray-100 rounded-lg p-4 overflow-x-auto text-xs leading-relaxed font-mono">
                  {activeScript}
                </pre>
              </div>
            </div>

            {/* Individual command copy */}
            {data.groups.length > 0 && activeTab === "create" && (
              <div className="card">
                <h2 className="text-lg font-semibold text-gray-900 mb-3">
                  Individual Commands
                </h2>
                <p className="text-sm text-gray-600 mb-4">
                  Copy individual group creation commands.
                </p>
                <div className="space-y-3">
                  {data.groups.map((g) => {
                    const cmd = `gcloud identity groups create "${g.email}" --display-name="${g.display_name}" --description="${g.description}" --labels="cloudidentity.googleapis.com/groups.discussion_forum"`;
                    return (
                      <div
                        key={g.email}
                        className="flex items-center gap-3 p-3 bg-gray-50 rounded-lg"
                      >
                        <div className="flex-1 min-w-0">
                          <p className="text-sm font-medium text-gray-900">
                            {g.display_name}
                          </p>
                          <p className="text-xs font-mono text-gray-500 truncate">
                            {g.email}
                          </p>
                        </div>
                        <button
                          onClick={() => copyToClipboard(cmd, g.email)}
                          className={`shrink-0 px-3 py-1.5 text-xs font-medium rounded-md transition-colors ${
                            copied === g.email
                              ? "bg-green-100 text-green-700"
                              : "bg-white text-gray-700 border border-gray-300 hover:bg-gray-50"
                          }`}
                        >
                          {copied === g.email ? "Copied!" : "Copy"}
                        </button>
                      </div>
                    );
                  })}
                </div>
              </div>
            )}
          </>
        )}
      </div>
    </ProtectedLayout>
  );
}
