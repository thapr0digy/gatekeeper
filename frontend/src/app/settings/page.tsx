"use client";

import { useState } from "react";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { updateUser } from "@/lib/api";
import {
  Card,
  CardHeader,
  CardContent,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";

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
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            Settings
          </h1>
          <p className="text-sm text-slate-500">
            Manage your account settings
          </p>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <Card>
            <CardHeader>
              <CardTitle>Profile</CardTitle>
            </CardHeader>
            <CardContent>
              <dl className="space-y-4">
                <div className="flex justify-between items-center">
                  <Label className="text-slate-500">Name</Label>
                  <span className="text-sm text-slate-900">
                    {user.first_name
                      ? `${user.first_name} ${user.last_name}`
                      : "—"}
                  </span>
                </div>
                <Separator />
                <div className="flex justify-between items-center">
                  <Label className="text-slate-500">Email</Label>
                  <span className="text-sm text-slate-900">{user.email}</span>
                </div>
                <Separator />
                <div className="flex justify-between items-center">
                  <Label className="text-slate-500">Department</Label>
                  <span className="text-sm text-slate-900">
                    {user.department || "—"}
                  </span>
                </div>
                <Separator />
                <div className="flex justify-between items-center">
                  <Label className="text-slate-500">Job Title</Label>
                  <span className="text-sm text-slate-900">
                    {user.job_title || "—"}
                  </span>
                </div>
                <Separator />
                <div className="flex justify-between items-center">
                  <Label className="text-slate-500">Role</Label>
                  <Badge
                    className={
                      user.is_admin
                        ? "bg-indigo-100 text-indigo-800 hover:bg-indigo-100"
                        : "bg-slate-100 text-slate-800 hover:bg-slate-100"
                    }
                  >
                    {user.is_admin ? "Admin" : "Member"}
                  </Badge>
                </div>
              </dl>
            </CardContent>
          </Card>

          <form onSubmit={handleSave}>
            <Card>
              <CardHeader>
                <CardTitle>Linked Accounts</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-2">
                  <Label htmlFor="github">GitHub Username</Label>
                  <Input
                    id="github"
                    type="text"
                    value={githubUsername}
                    onChange={(e) => setGithubUsername(e.target.value)}
                    placeholder="e.g. octocat"
                  />
                  <p className="text-xs text-slate-500">
                    Used for GitHub organization access management
                  </p>
                </div>

                {message && (
                  <div
                    className={`px-3 py-2 rounded-md text-sm ${
                      message.type === "success"
                        ? "bg-green-50 text-green-700"
                        : "bg-red-50 text-red-700"
                    }`}
                  >
                    {message.text}
                  </div>
                )}

                <div className="flex justify-end">
                  <Button type="submit" variant="default" disabled={saving}>
                    {saving ? "Saving..." : "Save Changes"}
                  </Button>
                </div>
              </CardContent>
            </Card>
          </form>
        </div>
      </div>
    </ProtectedLayout>
  );
}
