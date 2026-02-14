"use client";

import { useState } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { updateUser } from "@/lib/api";

export default function SettingsPage() {
  const { user, refetch } = useAuth();
  const [githubUsername, setGithubUsername] = useState(
    user?.github_username || ""
  );
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState<{
    type: "success" | "error";
    text: string;
  } | null>(null);

  if (!user) return null;

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setMessage(null);

    const response = await updateUser(user.id, {
      github_username: githubUsername || undefined,
    });

    if (response.error) {
      setMessage({ type: "error", text: response.error });
    } else {
      setMessage({ type: "success", text: "Settings saved." });
      refetch();
    }
    setSaving(false);
  };

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Settings</h1>
          <p className="text-gray-600">Manage your account settings</p>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          {/* Profile Info (read-only) */}
          <div className="card">
            <h2 className="text-lg font-semibold text-gray-900 mb-4">
              Profile
            </h2>
            <dl className="space-y-3">
              <div className="flex justify-between">
                <dt className="text-sm text-gray-500">Name</dt>
                <dd className="text-sm text-gray-900">
                  {user.first_name
                    ? `${user.first_name} ${user.last_name}`
                    : "—"}
                </dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-sm text-gray-500">Email</dt>
                <dd className="text-sm text-gray-900">{user.email}</dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-sm text-gray-500">Department</dt>
                <dd className="text-sm text-gray-900">
                  {user.department || "—"}
                </dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-sm text-gray-500">Job Title</dt>
                <dd className="text-sm text-gray-900">{user.job_title || "—"}</dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-sm text-gray-500">Role</dt>
                <dd className="text-sm text-gray-900">
                  {user.is_admin ? "Admin" : "Member"}
                </dd>
              </div>
            </dl>
          </div>

          {/* Editable settings */}
          <form onSubmit={handleSave} className="card">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            Linked Accounts
          </h2>
          <div className="space-y-4">
            <div>
              <label
                htmlFor="github"
                className="block text-sm font-medium text-gray-700 mb-1"
              >
                GitHub Username
              </label>
              <input
                id="github"
                type="text"
                value={githubUsername}
                onChange={(e) => setGithubUsername(e.target.value)}
                placeholder="e.g. octocat"
                className="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              />
              <p className="mt-1 text-xs text-gray-500">
                Used for GitHub organization access management
              </p>
            </div>
          </div>

          {message && (
            <div
              className={`mt-4 px-3 py-2 rounded-md text-sm ${
                message.type === "success"
                  ? "bg-green-50 text-green-700"
                  : "bg-red-50 text-red-700"
              }`}
            >
              {message.text}
            </div>
          )}

          <div className="mt-4 flex justify-end">
            <button
              type="submit"
              disabled={saving}
              className="btn-primary text-sm disabled:opacity-50"
            >
              {saving ? "Saving..." : "Save Changes"}
            </button>
          </div>
          </form>
        </div>
      </div>
    </ProtectedLayout>
  );
}
