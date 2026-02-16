"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth-context";
import { Shield, Settings, ChevronDown, ChevronUp, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { cn } from "@/lib/utils";

export default function LoginPage() {
  const { user, loading, refetch } = useAuth();
  const router = useRouter();
  const [testLoading, setTestLoading] = useState(false);
  const [showTestLogin, setShowTestLogin] = useState(false);

  // Test users for development
  const testUsers = [
    { email: "sarah.chen@company.com", name: "Sarah Chen", role: "CEO" },
    { email: "michael.rodriguez@company.com", name: "Michael Rodriguez", role: "VP of Engineering" },
    { email: "robert.kim@company.com", name: "Robert Kim", role: "Director of Engineering" },
    { email: "lisa.johnson@company.com", name: "Lisa Johnson", role: "Backend Engineering Manager" },
    { email: "carlos.martinez@company.com", name: "Carlos Martinez", role: "Frontend Engineering Manager" },
    { email: "emily.davis@company.com", name: "Emily Davis", role: "Infrastructure Engineering Manager" },
    { email: "alex.zhang@company.com", name: "Alex Zhang", role: "Senior Backend Engineer" },
    { email: "maria.garcia@company.com", name: "Maria Garcia", role: "Senior Frontend Engineer" },
  ];

  useEffect(() => {
    // After OAuth callback redirect, the auth cookie is already set.
    // Only refetch if we arrived here from the OAuth callback.
    const params = new URLSearchParams(window.location.search);
    if (params.has("auth") || document.cookie.includes("token")) {
      refetch();
    }
  }, [refetch]);

  useEffect(() => {
    if (!loading && user) {
      router.push("/dashboard");
    }
  }, [user, loading, router]);

  const handleGoogleLogin = () => {
    window.location.href = "/api/v1/auth/google";
  };

  const handleTestLogin = async (email: string) => {
    // Extra security: only allow in development environment
    if (process.env.NODE_ENV !== "development") {
      alert("Test login is not available in production");
      return;
    }

    setTestLoading(true);
    try {
      const response = await fetch("/api/v1/auth/test-login", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ email }),
      });

      if (response.ok) {
        // Refetch user data and redirect
        await refetch();
        router.push("/dashboard");
      } else {
        const error = await response.text();
        alert(`Test login failed: ${error}`);
      }
    } catch (err) {
      alert(`Test login failed: ${err}`);
    } finally {
      setTestLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-slate-50">
        <Loader2 className="h-8 w-8 animate-spin text-indigo-600" />
      </div>
    );
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-slate-50 p-4">
      <Card className="max-w-sm w-full shadow-md">
        <CardHeader className="items-center text-center pb-2">
          <Shield className="h-10 w-10 text-indigo-600 mb-3" />
          <h1 className="text-2xl font-semibold text-slate-900">Gatekeeper</h1>
          <p className="text-sm text-slate-500">Access Control Management</p>
        </CardHeader>

        <CardContent className="space-y-4">
          <Button
            variant="outline"
            className="w-full h-11 gap-3"
            onClick={handleGoogleLogin}
          >
            <svg className="w-5 h-5" viewBox="0 0 24 24">
              <path
                fill="#4285F4"
                d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"
              />
              <path
                fill="#34A853"
                d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"
              />
              <path
                fill="#FBBC05"
                d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"
              />
              <path
                fill="#EA4335"
                d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"
              />
            </svg>
            <span className="text-slate-700 font-medium">
              Sign in with Google
            </span>
          </Button>

          {/* Development Test Login */}
          {process.env.NODE_ENV === "development" && (
            <>
              <div className="relative">
                <div className="absolute inset-0 flex items-center">
                  <span className="w-full border-t border-slate-200" />
                </div>
                <div className="relative flex justify-center text-sm">
                  <span className="bg-card px-2 text-slate-500">Development Only</span>
                </div>
              </div>

              <Button
                variant="outline"
                className="w-full h-11 gap-2 border-indigo-300 bg-indigo-50 hover:bg-indigo-100 text-indigo-700"
                onClick={() => setShowTestLogin(!showTestLogin)}
              >
                <Settings className="h-4 w-4" />
                Test Login
                {showTestLogin ? (
                  <ChevronUp className="h-4 w-4 ml-auto" />
                ) : (
                  <ChevronDown className="h-4 w-4 ml-auto" />
                )}
              </Button>

              {showTestLogin && (
                <Card className="border-slate-200 bg-slate-50 shadow-none">
                  <CardContent className="p-4">
                    <p className="text-sm text-slate-600 mb-3 font-medium">Login as seeded user:</p>
                    <div className="space-y-2 max-h-64 overflow-y-auto">
                      {testUsers.map((testUser) => (
                        <button
                          key={testUser.email}
                          onClick={() => handleTestLogin(testUser.email)}
                          disabled={testLoading}
                          className={cn(
                            "w-full text-left p-3 border border-slate-200 rounded-lg",
                            "hover:bg-white hover:shadow-sm transition-all",
                            "disabled:opacity-50 disabled:cursor-not-allowed"
                          )}
                        >
                          <div className="font-medium text-slate-900 text-sm">{testUser.name}</div>
                          <div className="text-xs text-slate-500">{testUser.role}</div>
                          <div className="text-xs text-indigo-600">{testUser.email}</div>
                        </button>
                      ))}
                    </div>
                    {testLoading && (
                      <div className="flex items-center justify-center mt-3 text-sm text-indigo-600">
                        <Loader2 className="h-4 w-4 animate-spin mr-2" />
                        Logging in...
                      </div>
                    )}
                  </CardContent>
                </Card>
              )}
            </>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
