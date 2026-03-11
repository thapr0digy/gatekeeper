"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Shield,
  LayoutDashboard,
  AppWindow,
  KeyRound,
  CheckCircle,
  Users,
  ScrollText,
  Terminal,
  Settings,
  PanelLeftClose,
  PanelLeftOpen,
  LogOut,
  Network,
  RefreshCw,
  ShieldAlert,
  SearchCheck,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { useAuth } from "@/lib/auth-context";
import { logout } from "@/lib/api";
import { useSidebar } from "@/components/sidebar-context";
import { Button } from "@/components/ui/button";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Separator } from "@/components/ui/separator";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

interface NavItem {
  label: string;
  href: string;
  icon: React.ComponentType<{ className?: string }>;
}

const mainNavItems: NavItem[] = [
  { label: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
  { label: "Applications", href: "/applications", icon: AppWindow },
  { label: "My Requests", href: "/requests", icon: KeyRound },
  { label: "Approvals", href: "/approvals", icon: CheckCircle },
  { label: "Users", href: "/users", icon: Users },
  { label: "Audit Log", href: "/audit", icon: ScrollText },
];

const adminNavItems: NavItem[] = [
  { label: "Workspace Groups", href: "/admin/workspace/groups", icon: Users },
  { label: "Org Structure", href: "/admin/workspace/org-units", icon: Network },
  { label: "Integration Sync", href: "/admin/integrations/sync", icon: RefreshCw },
  { label: "Drift Detection", href: "/admin/drift", icon: SearchCheck },
  { label: "Revocations", href: "/admin/revocations", icon: ShieldAlert },
  { label: "Group Scripts", href: "/admin/group-scripts", icon: Terminal },
  { label: "Settings", href: "/admin/settings", icon: Settings },
];

function getUserInitials(firstName?: string, lastName?: string): string {
  const first = firstName?.charAt(0)?.toUpperCase() ?? "";
  const last = lastName?.charAt(0)?.toUpperCase() ?? "";
  return first + last || "?";
}

function NavItemLink({
  item,
  isActive,
  collapsed,
}: {
  item: NavItem;
  isActive: boolean;
  collapsed: boolean;
}) {
  const Icon = item.icon;

  const linkContent = (
    <Link
      href={item.href}
      className={cn(
        "flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors",
        isActive
          ? "bg-indigo-50 text-indigo-600 border-l-2 border-indigo-600"
          : "text-slate-700 hover:bg-slate-100",
        collapsed && "justify-center px-0"
      )}
    >
      <Icon className={cn("h-5 w-5 shrink-0", isActive && "text-indigo-600")} />
      {!collapsed && <span>{item.label}</span>}
    </Link>
  );

  if (collapsed) {
    return (
      <Tooltip>
        <TooltipTrigger asChild>{linkContent}</TooltipTrigger>
        <TooltipContent side="right" sideOffset={8}>
          {item.label}
        </TooltipContent>
      </Tooltip>
    );
  }

  return linkContent;
}

export function Sidebar() {
  const pathname = usePathname();
  const { user } = useAuth();
  const { collapsed, toggle } = useSidebar();

  const isActive = (href: string) => {
    if (href === "/dashboard") {
      return pathname === "/dashboard" || pathname === "/";
    }
    return pathname.startsWith(href);
  };

  const initials = getUserInitials(user?.first_name, user?.last_name);
  const displayName =
    user?.first_name && user?.last_name
      ? `${user.first_name} ${user.last_name}`
      : user?.email ?? "User";

  return (
    <TooltipProvider delayDuration={0}>
      <aside
        className={cn(
          "h-screen flex flex-col bg-white border-r border-slate-200 transition-all duration-200",
          collapsed ? "w-16" : "w-60"
        )}
      >
        {/* Header */}
        <div className="flex items-center gap-3 px-4 py-5">
          <Shield className="h-7 w-7 shrink-0 text-indigo-600" />
          {!collapsed && (
            <span className="text-lg font-semibold text-slate-900 tracking-tight">
              Gatekeeper
            </span>
          )}
        </div>

        {/* Main navigation */}
        <nav className="flex-1 overflow-y-auto px-3 py-2 space-y-1">
          {mainNavItems.map((item) => (
            <NavItemLink
              key={item.href}
              item={item}
              isActive={isActive(item.href)}
              collapsed={collapsed}
            />
          ))}

          {/* Admin section */}
          {user?.is_admin && (
            <>
              <Separator className="my-3" />
              <div className={cn("mb-1", !collapsed && "px-3")}>
                {!collapsed && (
                  <span className="text-xs font-medium uppercase tracking-wider text-slate-400">
                    Admin
                  </span>
                )}
              </div>
              {adminNavItems.map((item) => (
                <NavItemLink
                  key={item.href}
                  item={item}
                  isActive={isActive(item.href)}
                  collapsed={collapsed}
                />
              ))}
            </>
          )}
        </nav>

        {/* Footer */}
        <div className="border-t border-slate-200 p-3 space-y-2">
          {/* User menu */}
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <button
                className={cn(
                  "flex w-full items-center gap-3 rounded-md p-2 text-left transition-colors hover:bg-slate-100",
                  collapsed && "justify-center"
                )}
              >
                <Avatar className="h-8 w-8 shrink-0">
                  <AvatarFallback className="bg-indigo-100 text-indigo-700 text-xs font-medium">
                    {initials}
                  </AvatarFallback>
                </Avatar>
                {!collapsed && (
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-medium text-slate-900">
                      {displayName}
                    </p>
                    <p className="truncate text-xs text-slate-500">
                      {user?.email}
                    </p>
                  </div>
                )}
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuContent
              side={collapsed ? "right" : "top"}
              align="start"
              className="w-56"
            >
              <div className="px-2 py-1.5">
                <p className="text-sm font-medium">{displayName}</p>
                <p className="text-xs text-muted-foreground">{user?.email}</p>
              </div>
              <DropdownMenuSeparator />
              <DropdownMenuItem asChild>
                <Link href="/settings" className="cursor-pointer">
                  <Settings className="mr-2 h-4 w-4" />
                  Settings
                </Link>
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                onClick={() => logout()}
                className="cursor-pointer text-red-600 focus:text-red-600"
              >
                <LogOut className="mr-2 h-4 w-4" />
                Sign out
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>

          {/* Collapse toggle */}
          {collapsed ? (
            <Tooltip>
              <TooltipTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={toggle}
                  className="w-full"
                  aria-label="Expand sidebar"
                >
                  <PanelLeftOpen className="h-5 w-5 text-slate-500" />
                </Button>
              </TooltipTrigger>
              <TooltipContent side="right" sideOffset={8}>
                Expand sidebar
              </TooltipContent>
            </Tooltip>
          ) : (
            <Button
              variant="ghost"
              size="sm"
              onClick={toggle}
              className="w-full justify-start gap-2 text-slate-500"
              aria-label="Collapse sidebar"
            >
              <PanelLeftClose className="h-5 w-5" />
              <span>Collapse</span>
            </Button>
          )}
        </div>
      </aside>
    </TooltipProvider>
  );
}
