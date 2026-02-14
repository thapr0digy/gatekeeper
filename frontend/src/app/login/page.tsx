"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth-context";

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
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-blue-600 p-4">
      <div className="bg-white rounded-xl shadow-lg max-w-md w-full p-8">
        <div className="text-center mb-8">
          <div className="w-16 h-16 mx-auto mb-4 bg-blue-100 rounded-full flex items-center justify-center">
            <div className="grid grid-cols-2 gap-1">
              <div className="w-2 h-2 bg-white rounded-full"></div>
              <div className="w-2 h-2 bg-blue-300 rounded-full"></div>
              <div className="w-2 h-2 bg-blue-300 rounded-full"></div>
              <div className="w-2 h-2 bg-white rounded-full"></div>
            </div>
          </div>
          <h1 className="text-3xl font-bold text-gray-900">Gatekeeper</h1>
          <p className="mt-2 text-gray-600">Access Control Management</p>
        </div>

        <div className="space-y-4">
          <button
            onClick={handleGoogleLogin}
            className="w-full flex items-center justify-center gap-3 px-4 py-3 border border-gray-300 rounded-lg shadow-sm bg-white hover:bg-gray-50 transition-colors"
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
            <span className="text-gray-700 font-medium">
              Sign in with Google
            </span>
          </button>

          {/* Development Test Login */}
          {process.env.NODE_ENV === "development" && (
            <>
              <div className="relative">
                <div className="absolute inset-0 flex items-center">
                  <span className="w-full border-t border-gray-300" />
                </div>
                <div className="relative flex justify-center text-sm">
                  <span className="bg-white px-2 text-gray-500">Development Only</span>
                </div>
              </div>

              <button
                onClick={() => setShowTestLogin(!showTestLogin)}
                className="w-full flex items-center justify-center gap-2 px-4 py-3 border border-blue-300 rounded-lg bg-blue-50 hover:bg-blue-100 transition-colors text-blue-700 font-medium"
              >
                <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" />
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                </svg>
                Test Login ({showTestLogin ? "Hide" : "Show"})
              </button>

              {showTestLogin && (
                <div className="border border-gray-200 rounded-lg p-4 bg-gray-50">
                  <p className="text-sm text-gray-600 mb-3 font-medium">Login as seeded user:</p>
                  <div className="space-y-2 max-h-64 overflow-y-auto">
                    {testUsers.map((testUser) => (
                      <button
                        key={testUser.email}
                        onClick={() => handleTestLogin(testUser.email)}
                        disabled={testLoading}
                        className="w-full text-left p-3 border border-gray-200 rounded-lg hover:bg-white hover:shadow-sm transition-all disabled:opacity-50 disabled:cursor-not-allowed"
                      >
                        <div className="font-medium text-gray-900 text-sm">{testUser.name}</div>
                        <div className="text-xs text-gray-500">{testUser.role}</div>
                        <div className="text-xs text-blue-600">{testUser.email}</div>
                      </button>
                    ))}
                  </div>
                  {testLoading && (
                    <div className="flex items-center justify-center mt-3 text-sm text-blue-600">
                      <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-blue-600 mr-2"></div>
                      Logging in...
                    </div>
                  )}
                </div>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  );
}
