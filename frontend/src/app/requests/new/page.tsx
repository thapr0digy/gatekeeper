"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { ProtectedLayout } from "@/components/protected-layout";
import { getApplications, getApplication, getRoles, getMyRoles, createAccessRequest } from "@/lib/api";
import { Application, Role, ExpirationOption, CriticalityLevel } from "@/lib/types";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardHeader, CardContent } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";

// Default expiration options by criticality (in case API doesn't return them)
const defaultExpirationOptions: Record<CriticalityLevel, ExpirationOption[]> = {
  critical: [
    { hours: 4, label: "4 hours" },
    { hours: 8, label: "8 hours", is_default: true },
    { hours: 24, label: "24 hours (maximum)" },
  ],
  sensitive: [
    { hours: 24, label: "1 day" },
    { hours: 72, label: "3 days", is_default: true },
    { hours: 168, label: "7 days (maximum)" },
  ],
  standard: [
    { hours: 72, label: "3 days" },
    { hours: 168, label: "7 days", is_default: true },
    { hours: 336, label: "14 days (maximum)" },
  ],
};

const criticalityInfo: Record<CriticalityLevel, { label: string; color: string }> = {
  critical: { label: "Critical", color: "border-red-200 bg-red-50 text-red-700" },
  sensitive: { label: "Sensitive", color: "border-orange-200 bg-orange-50 text-orange-700" },
  standard: { label: "Standard", color: "border-green-200 bg-green-50 text-green-700" },
};

export default function NewRequestPage() {
  const router = useRouter();
  const [applications, setApplications] = useState<Application[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [myRoleIds, setMyRoleIds] = useState<Set<string>>(new Set());
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [selectedApp, setSelectedApp] = useState<string>("");
  const [selectedAppDetails, setSelectedAppDetails] = useState<Application | null>(null);
  const [selectedRole, setSelectedRole] = useState<string>("");
  const [justification, setJustification] = useState("");
  const [selectedExpirationHours, setSelectedExpirationHours] = useState<number | null>(null);

  useEffect(() => {
    async function fetchInitialData() {
      // Fetch applications
      const appsResponse = await getApplications();
      if (appsResponse.data) {
        setApplications(appsResponse.data);
      }

      // Fetch user's current roles
      const myRolesResponse = await getMyRoles();
      if (myRolesResponse.data) {
        const roleIds = new Set(myRolesResponse.data.map((role) => role.id));
        setMyRoleIds(roleIds);
      }

      setLoading(false);
    }
    fetchInitialData();
  }, []);

  useEffect(() => {
    async function fetchRolesAndAppDetails() {
      if (!selectedApp) {
        setRoles([]);
        setSelectedAppDetails(null);
        setSelectedExpirationHours(null);
        return;
      }

      // Fetch roles
      const rolesResponse = await getRoles(selectedApp);
      if (rolesResponse.data) {
        setRoles(rolesResponse.data);
      }

      // Fetch application details for expiration options
      const appResponse = await getApplication(selectedApp);
      if (appResponse.data) {
        setSelectedAppDetails(appResponse.data);
        // Set default expiration
        const options = getExpirationOptions(appResponse.data);
        const defaultOption = options.find((o) => o.is_default) || options[1] || options[0];
        if (defaultOption) {
          setSelectedExpirationHours(defaultOption.hours);
        }
      }
    }
    fetchRolesAndAppDetails();
  }, [selectedApp]);

  const getExpirationOptions = (app: Application): ExpirationOption[] => {
    if (app.expiration_options && app.expiration_options.length > 0) {
      return app.expiration_options;
    }
    const level = app.criticality_level || "standard";
    return defaultExpirationOptions[level];
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSubmitting(true);

    // Calculate expiration date from selected hours
    let expiresAt: string | undefined;
    if (selectedExpirationHours) {
      const expirationDate = new Date();
      expirationDate.setHours(expirationDate.getHours() + selectedExpirationHours);
      expiresAt = expirationDate.toISOString();
    }

    const response = await createAccessRequest({
      role_id: selectedRole,
      justification,
      expires_at: expiresAt,
    });

    if (response.error) {
      setError(response.error);
      setSubmitting(false);
      return;
    }

    router.push("/requests");
  };

  return (
    <ProtectedLayout>
      <div className="max-w-2xl mx-auto space-y-6">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">
            Request New Access
          </h1>
          <p className="text-slate-600">
            Submit a request for access to an application role
          </p>
        </div>

        <Card>
          <CardHeader>
            <form id="access-request-form" onSubmit={handleSubmit} className="space-y-6">
              {error && (
                <div className="p-3 bg-red-50 border border-red-200 rounded-md text-red-700 text-sm">
                  {error}
                </div>
              )}

              <div className="space-y-2">
                <Label htmlFor="application">Application</Label>
                {loading ? (
                  <div className="flex h-9 w-full rounded-md border border-input bg-slate-100 px-3 py-2 text-sm text-muted-foreground">
                    Loading...
                  </div>
                ) : (
                  <select
                    id="application"
                    value={selectedApp}
                    onChange={(e) => {
                      setSelectedApp(e.target.value);
                      setSelectedRole("");
                    }}
                    className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-2 text-sm shadow-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
                    required
                  >
                    <option value="">Select an application</option>
                    {applications.map((app) => (
                      <option key={app.id} value={app.id}>
                        {app.name}
                      </option>
                    ))}
                  </select>
                )}
              </div>

              <div className="space-y-2">
                <Label htmlFor="role">Role</Label>
                {(() => {
                  const availableRoles = roles.filter((role) => !myRoleIds.has(role.id));
                  return (
                    <>
                      <select
                        id="role"
                        value={selectedRole}
                        onChange={(e) => setSelectedRole(e.target.value)}
                        className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-2 text-sm shadow-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
                        required
                        disabled={!selectedApp || availableRoles.length === 0}
                      >
                        <option value="">
                          {!selectedApp
                            ? "Select an application first"
                            : availableRoles.length === 0
                            ? "No roles available to request"
                            : "Select a role"}
                        </option>
                        {availableRoles.map((role) => (
                          <option key={role.id} value={role.id}>
                            {role.description || role.name}
                          </option>
                        ))}
                      </select>
                      {selectedApp && availableRoles.length === 0 && roles.length > 0 && (
                        <p className="mt-1 text-sm text-amber-600">
                          You already have access to all roles in this application
                        </p>
                      )}
                    </>
                  );
                })()}
              </div>

              <div className="space-y-2">
                <Label htmlFor="justification">Justification</Label>
                <Textarea
                  id="justification"
                  value={justification}
                  onChange={(e) => setJustification(e.target.value)}
                  className="min-h-[100px]"
                  placeholder="Explain why you need this access..."
                  required
                />
              </div>

              {selectedAppDetails && (
                <div className="space-y-2">
                  <Label>Access Duration</Label>
                  <div className="mb-2">
                    <Badge
                      variant="outline"
                      className={cn(criticalityInfo[selectedAppDetails.criticality_level || "standard"].color)}
                    >
                      {criticalityInfo[selectedAppDetails.criticality_level || "standard"].label} System
                    </Badge>
                  </div>
                  <div className="space-y-2">
                    {getExpirationOptions(selectedAppDetails).map((option) => (
                      <label
                        key={option.hours}
                        className={cn(
                          "flex items-center p-3 border rounded-lg cursor-pointer transition-colors",
                          selectedExpirationHours === option.hours
                            ? "border-indigo-500 bg-indigo-50"
                            : "border-slate-200 hover:border-slate-300"
                        )}
                      >
                        <input
                          type="radio"
                          name="expiration"
                          value={option.hours}
                          checked={selectedExpirationHours === option.hours}
                          onChange={() => setSelectedExpirationHours(option.hours)}
                          className="h-4 w-4 text-indigo-600 border-slate-300 focus:ring-indigo-500"
                        />
                        <span className="ml-3 text-sm text-slate-900">
                          {option.label}
                          {option.is_default && (
                            <span className="ml-2 text-xs text-slate-500">(recommended)</span>
                          )}
                        </span>
                      </label>
                    ))}
                  </div>
                  <p className="mt-2 text-xs text-slate-500">
                    Access will automatically expire after the selected duration
                  </p>
                </div>
              )}

              <div className="flex gap-3">
                <Button
                  type="submit"
                  className="flex-1"
                  disabled={
                    submitting ||
                    !selectedApp ||
                    !selectedRole ||
                    !justification.trim() ||
                    !selectedExpirationHours
                  }
                >
                  {submitting ? "Submitting..." : "Submit Request"}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => router.back()}
                >
                  Cancel
                </Button>
              </div>
            </form>
          </CardHeader>
        </Card>
      </div>
    </ProtectedLayout>
  );
}
