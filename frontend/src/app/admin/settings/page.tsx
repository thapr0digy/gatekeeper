"use client";

import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import {
  Card,
  CardHeader,
  CardContent,
  CardTitle,
  CardDescription,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";
import {
  Globe,
  KeyRound,
  RefreshCw,
  Shield,
  Users,
  GitBranch,
} from "lucide-react";

interface SettingSectionProps {
  icon: React.ReactNode;
  title: string;
  description: string;
  status: "configured" | "not_configured" | "coming_soon";
  children?: React.ReactNode;
}

function SettingSection({
  icon,
  title,
  description,
  status,
  children,
}: SettingSectionProps) {
  const statusBadge = {
    configured: (
      <Badge className="bg-green-100 text-green-800 border-transparent hover:bg-green-100">
        Configured
      </Badge>
    ),
    not_configured: (
      <Badge className="bg-amber-100 text-amber-800 border-transparent hover:bg-amber-100">
        Not Configured
      </Badge>
    ),
    coming_soon: (
      <Badge variant="secondary">Coming Soon</Badge>
    ),
  };

  return (
    <Card>
      <CardHeader>
        <div className="flex items-start justify-between">
          <div className="flex items-start gap-3">
            <div className="rounded-md bg-slate-100 p-2 text-slate-600">
              {icon}
            </div>
            <div>
              <CardTitle className="text-base">{title}</CardTitle>
              <CardDescription className="mt-1">{description}</CardDescription>
            </div>
          </div>
          {statusBadge[status]}
        </div>
      </CardHeader>
      {children && (
        <CardContent>{children}</CardContent>
      )}
    </Card>
  );
}

export default function AdminSettingsPage() {
  const { user } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (user && !user.is_admin) {
      router.push("/dashboard");
    }
  }, [user, router]);

  if (!user?.is_admin) return null;

  return (
    <ProtectedLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
            System Settings
          </h1>
          <p className="text-sm text-slate-500">
            Configure integrations, authentication, and platform behavior
          </p>
        </div>

        <div className="space-y-4">
          <h2 className="text-sm font-medium uppercase tracking-wider text-slate-400">
            Authentication
          </h2>
          <SettingSection
            icon={<KeyRound className="h-5 w-5" />}
            title="Google OAuth"
            description="SSO authentication via Google Workspace. Controls who can sign in to Gatekeeper."
            status="configured"
          >
            <dl className="grid grid-cols-2 gap-x-6 gap-y-3 text-sm">
              <div>
                <dt className="text-slate-500">Provider</dt>
                <dd className="font-medium text-slate-900">Google Workspace</dd>
              </div>
              <div>
                <dt className="text-slate-500">Token Lifetime</dt>
                <dd className="font-medium text-slate-900">24 hours</dd>
              </div>
            </dl>
          </SettingSection>
        </div>

        <Separator />

        <div className="space-y-4">
          <h2 className="text-sm font-medium uppercase tracking-wider text-slate-400">
            Integrations
          </h2>

          <SettingSection
            icon={<Globe className="h-5 w-5" />}
            title="Google Workspace Sync"
            description="Synchronize organizational data, groups, and user directory from Google Workspace."
            status="not_configured"
          >
            <p className="text-sm text-slate-500">
              Requires a Google service account with domain-wide delegation.
              Configure <code className="text-xs bg-slate-100 px-1.5 py-0.5 rounded font-mono">GOOGLE_SERVICE_ACCOUNT_FILE</code> and <code className="text-xs bg-slate-100 px-1.5 py-0.5 rounded font-mono">GOOGLE_ADMIN_EMAIL</code> environment variables to enable.
            </p>
          </SettingSection>

          <SettingSection
            icon={<GitBranch className="h-5 w-5" />}
            title="GitHub Integration"
            description="Manage GitHub organization access and automate team membership based on application roles."
            status="not_configured"
          >
            <p className="text-sm text-slate-500">
              Connect a GitHub organization to enable automated access provisioning and revocation.
            </p>
          </SettingSection>

          <SettingSection
            icon={<Users className="h-5 w-5" />}
            title="Rippling HRIS"
            description="Sync employee data, org hierarchy, and employment status from Rippling."
            status="coming_soon"
          />

          <SettingSection
            icon={<Shield className="h-5 w-5" />}
            title="Okta Provisioning"
            description="Provision and deprovision access to third-party applications via Okta."
            status="coming_soon"
          />
        </div>

        <Separator />

        <div className="space-y-4">
          <h2 className="text-sm font-medium uppercase tracking-wider text-slate-400">
            Platform
          </h2>

          <SettingSection
            icon={<RefreshCw className="h-5 w-5" />}
            title="Permission Sync"
            description="Automatic synchronization of admin permissions from Google Workspace groups."
            status="configured"
          >
            <dl className="grid grid-cols-2 gap-x-6 gap-y-3 text-sm">
              <div>
                <dt className="text-slate-500">Admin Group</dt>
                <dd className="font-medium text-slate-900">gatekeeper-admins</dd>
              </div>
              <div>
                <dt className="text-slate-500">Sync Interval</dt>
                <dd className="font-medium text-slate-900">Every hour</dd>
              </div>
            </dl>
          </SettingSection>
        </div>
      </div>
    </ProtectedLayout>
  );
}
