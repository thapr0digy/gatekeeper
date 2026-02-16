# Frontend Redesign Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Transform Gatekeeper's frontend from a functional prototype into a polished enterprise SaaS product with collapsible sidebar navigation, Shadcn/ui components, and a slate+indigo color palette.

**Architecture:** Replace the current top nav + centered content layout with a sidebar + main content layout. Install Shadcn/ui for professional component primitives. Migrate all pages from hand-built Tailwind classes to Shadcn components with the new slate+indigo theme. Each page retains its existing data-fetching logic and API calls unchanged.

**Tech Stack:** Next.js 16, React 19, Shadcn/ui (Radix + Tailwind), Lucide React icons, Tailwind CSS 3.4, Bun runtime

**Design doc:** `docs/plans/2026-02-15-frontend-redesign-design.md`

---

### Task 1: Install Shadcn/ui Dependencies and Configure Theme

**Files:**
- Modify: `frontend/package.json`
- Modify: `frontend/tailwind.config.ts`
- Create: `frontend/src/lib/utils.ts`
- Modify: `frontend/src/app/globals.css`
- Modify: `frontend/tsconfig.json` (verify paths alias)

**Step 1: Install Shadcn/ui peer dependencies**

Run from `frontend/`:
```bash
bun add class-variance-authority clsx tailwind-merge lucide-react tailwindcss-animate
```

**Step 2: Create the cn() utility**

Create `frontend/src/lib/utils.ts`:
```ts
import { type ClassValue, clsx } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}
```

**Step 3: Update Tailwind config with Shadcn CSS variable theme**

Replace `frontend/tailwind.config.ts` with Shadcn-compatible config that uses CSS custom properties for theming. Extend with `tailwindcss-animate` plugin. Map Shadcn color tokens (background, foreground, card, primary, secondary, muted, accent, destructive, border, input, ring) to CSS variables. Use slate for neutrals, indigo for primary.

**Step 4: Replace globals.css with Shadcn CSS variables**

Replace `frontend/src/app/globals.css` with:
- CSS `:root` block defining all Shadcn HSL color variables using slate+indigo palette
- `@layer base` applying `bg-background text-foreground` to body
- Remove old `.btn`, `.card`, `.input`, `.label`, `.badge` custom classes (Shadcn replaces them)

**Step 5: Verify build**

Run: `bun run build` from `frontend/`
Expected: Build succeeds (pages will look broken temporarily since old CSS classes are removed)

**Step 6: Commit**

```bash
git add frontend/
git commit -m "feat(frontend): install shadcn/ui dependencies and configure slate+indigo theme"
```

---

### Task 2: Install Core Shadcn/ui Components

**Files:**
- Create: `frontend/src/components/ui/button.tsx`
- Create: `frontend/src/components/ui/card.tsx`
- Create: `frontend/src/components/ui/badge.tsx`
- Create: `frontend/src/components/ui/input.tsx`
- Create: `frontend/src/components/ui/label.tsx`
- Create: `frontend/src/components/ui/textarea.tsx`
- Create: `frontend/src/components/ui/select.tsx`
- Create: `frontend/src/components/ui/dialog.tsx`
- Create: `frontend/src/components/ui/dropdown-menu.tsx`
- Create: `frontend/src/components/ui/tooltip.tsx`
- Create: `frontend/src/components/ui/separator.tsx`
- Create: `frontend/src/components/ui/avatar.tsx`
- Create: `frontend/src/components/ui/skeleton.tsx`
- Create: `frontend/src/components/ui/table.tsx`
- Create: `frontend/src/components/ui/checkbox.tsx`
- Create: `frontend/src/components/ui/sheet.tsx`

**Step 1: Install Radix primitives needed by Shadcn components**

```bash
bun add @radix-ui/react-dialog @radix-ui/react-dropdown-menu @radix-ui/react-label @radix-ui/react-select @radix-ui/react-separator @radix-ui/react-slot @radix-ui/react-tooltip @radix-ui/react-avatar @radix-ui/react-checkbox
```

**Step 2: Create each Shadcn component file**

For each component, create the standard Shadcn/ui implementation using Radix primitives + CVA + cn() utility. Follow the official Shadcn/ui source exactly. Key components:

- **Button**: Variants: default (indigo), destructive (red), outline, secondary, ghost, link. Sizes: default, sm, lg, icon.
- **Card**: CardHeader, CardTitle, CardDescription, CardContent, CardFooter.
- **Badge**: Variants: default (indigo), secondary, destructive, outline. Plus custom status variants: success, warning, pending.
- **Table**: Table, TableHeader, TableBody, TableFooter, TableHead, TableRow, TableCell, TableCaption.
- **Dialog**: Full Shadcn dialog with overlay, content, header, footer, title, description.
- **DropdownMenu**: Full Shadcn dropdown with trigger, content, item, separator, label.
- **Input, Label, Textarea, Select**: Standard Shadcn form components.
- **Avatar**: AvatarImage + AvatarFallback.
- **Tooltip**: TooltipProvider, Tooltip, TooltipTrigger, TooltipContent.
- **Separator, Skeleton, Checkbox, Sheet**: Standard Shadcn implementations.

**Step 3: Verify build**

Run: `bun run build`
Expected: Build succeeds (components exist but aren't used yet)

**Step 4: Commit**

```bash
git add frontend/src/components/ui/
git commit -m "feat(frontend): add shadcn/ui component library"
```

---

### Task 3: Build Sidebar Navigation Component

**Files:**
- Create: `frontend/src/components/sidebar.tsx`
- Create: `frontend/src/components/sidebar-context.tsx`

**Step 1: Create sidebar collapse state context**

Create `frontend/src/components/sidebar-context.tsx`:
- `SidebarProvider` with `collapsed` boolean state (default: false)
- `useSidebar()` hook returning `{ collapsed, setCollapsed, toggle }`
- Persist collapse state in `localStorage` key `gatekeeper-sidebar-collapsed`

**Step 2: Create the Sidebar component**

Create `frontend/src/components/sidebar.tsx`:
- Width: 240px expanded, 64px collapsed, smooth transition (`transition-all duration-200`)
- **Header**: Shield/lock icon + "Gatekeeper" wordmark (hidden when collapsed)
- **Main nav section** with items:
  - Dashboard (`LayoutDashboard` icon from lucide-react)
  - Applications (`AppWindow`)
  - My Requests (`KeyRound`)
  - Approvals (`CheckCircle`)
  - Users (`Users`)
  - Audit Log (`ScrollText`)
- **Admin section** (only if `user.is_admin`), separated by `Separator`:
  - Group Scripts (`Terminal`)
  - Settings (`Settings`)
- **Footer**:
  - User avatar (Shadcn Avatar with initials fallback) + name + email (hidden when collapsed)
  - Dropdown menu on click: Settings link, Sign out button
  - Collapse toggle button (`PanelLeftClose` / `PanelLeftOpen` icon)
- **Active state**: `bg-indigo-50 text-indigo-600 border-l-2 border-indigo-600` on active nav item
- **Hover state**: `hover:bg-slate-100` on inactive items
- **Tooltips**: Show nav item label in tooltip when sidebar is collapsed (use Shadcn Tooltip)

**Step 3: Verify component renders**

Run: `bun run build`

**Step 4: Commit**

```bash
git add frontend/src/components/sidebar.tsx frontend/src/components/sidebar-context.tsx
git commit -m "feat(frontend): add collapsible sidebar navigation component"
```

---

### Task 4: Restructure App Layout (Replace Top Nav with Sidebar)

**Files:**
- Modify: `frontend/src/app/layout.tsx`
- Modify: `frontend/src/components/protected-layout.tsx`
- Delete: `frontend/src/components/nav.tsx` (replaced by sidebar)

**Step 1: Update root layout**

Modify `frontend/src/app/layout.tsx`:
- Wrap `AuthProvider` children with `SidebarProvider` and `TooltipProvider`
- Keep Inter font and metadata unchanged

**Step 2: Update ProtectedLayout**

Modify `frontend/src/components/protected-layout.tsx`:
- Replace `<Nav />` + centered `<main>` with flex layout:
  ```
  <div className="flex h-screen">
    <Sidebar />
    <main className="flex-1 overflow-auto bg-slate-50">
      <div className="max-w-7xl mx-auto py-8 px-6">
        {children}
      </div>
    </main>
  </div>
  ```
- Update loading spinner to use indigo colors and slate background
- Import Sidebar instead of Nav

**Step 3: Delete old nav.tsx**

Remove `frontend/src/components/nav.tsx` since sidebar replaces it entirely.

**Step 4: Verify build and test navigation**

Run: `bun run dev`
Verify: Sidebar renders, links work, collapse toggle works, logout works.

**Step 5: Commit**

```bash
git add -A frontend/src/
git commit -m "feat(frontend): replace top nav with sidebar layout"
```

---

### Task 5: Redesign Login Page

**Files:**
- Modify: `frontend/src/app/login/page.tsx`

**Step 1: Redesign login page**

Update to enterprise SaaS login:
- Full-screen slate-50 background (not blue-600)
- Centered Shadcn Card (max-w-sm) with subtle shadow
- Logo: Shield icon (from lucide-react) + "Gatekeeper" text + "Access Control Management" subtitle
- Google sign-in button: Shadcn Button variant="outline" with Google SVG icon
- Dev test login: Same expandable section but with Shadcn components (Button, Card)
- Color updates: Replace all blue-* with indigo-*, gray-* with slate-*

**Step 2: Verify build**

Run: `bun run dev`, visit `/login`

**Step 3: Commit**

```bash
git add frontend/src/app/login/page.tsx
git commit -m "feat(frontend): redesign login page with enterprise SaaS styling"
```

---

### Task 6: Redesign Dashboard Page

**Files:**
- Modify: `frontend/src/app/dashboard/page.tsx`

**Step 1: Redesign dashboard**

Update dashboard with Shadcn components:
- **Page header**: `text-2xl font-semibold tracking-tight text-slate-900` for title, `text-sm text-slate-500` for subtitle
- **Stat cards**: Use Shadcn Card. Each card gets a subtle Lucide icon (top-right, text-slate-300). Large number in `text-3xl font-semibold text-slate-900` (not blue). Stat label in `text-sm text-slate-500`. Link in `text-sm text-indigo-600`.
- **My Access table**: Shadcn Card wrapping Shadcn Table. Use `TableHeader`, `TableRow`, `TableHead`, `TableBody`, `TableCell`. Add Badge for role names.
- **Pending approvals list**: Shadcn Card with Avatar for requester, cleaner row layout.
- **Loading states**: Replace spinner with Shadcn Skeleton components.
- Replace all `gray-*` with `slate-*`, `blue-*` with `indigo-*` throughout.

**Step 2: Verify**

Run: `bun run dev`, check dashboard

**Step 3: Commit**

```bash
git add frontend/src/app/dashboard/page.tsx
git commit -m "feat(frontend): redesign dashboard with shadcn components"
```

---

### Task 7: Redesign Applications Page

**Files:**
- Modify: `frontend/src/app/applications/page.tsx`

**Step 1: Redesign applications page**

This is the most complex page. Update:
- **Page header**: Title + description left-aligned, "Add" Button (Shadcn, variant=default) right-aligned in flex row. Only show Add button for admins.
- **Application cards**: Shadcn Card with CardHeader (name + app_type Badge), CardContent (description, criticality Badge, inactive Badge). Expandable roles section with cleaner styling.
- **Roles list inside expanded card**: Shadcn Table inside a slate-50 background section.
- **Create/Edit modal**: Replace hand-built modal with Shadcn Dialog. Use Shadcn Input, Label, Textarea, Select, Checkbox for form fields. Keep the three-factor classification logic and real-time preview. Use Shadcn Badge for criticality preview.
- **Delete confirmation**: Shadcn Dialog with destructive Button.
- **Criticality badges**: Custom Badge variants - critical (red), sensitive (amber/orange), standard (green).
- Replace all inline SVGs with Lucide icons (`ChevronDown`, `ChevronUp`, `Pencil`, `Trash2`, `Plus`, `X`).

**Step 2: Verify**

Run: `bun run dev`, test CRUD operations on applications

**Step 3: Commit**

```bash
git add frontend/src/app/applications/page.tsx
git commit -m "feat(frontend): redesign applications page with shadcn components"
```

---

### Task 8: Redesign Access Requests and New Request Pages

**Files:**
- Modify: `frontend/src/app/requests/page.tsx`
- Modify: `frontend/src/app/requests/new/page.tsx`

**Step 1: Redesign requests list page**

- Page header with "New Request" as primary Button CTA
- Status filter tabs using Shadcn Button variant="ghost" / variant="secondary" for active
- Request items in Shadcn Cards with Avatar, Badge for status, timestamps
- Cancel action as Shadcn Button variant="destructive" size="sm"
- Replace all color tokens

**Step 2: Redesign new request form**

- Shadcn Card wrapping the form
- Shadcn Select for application and role dropdowns
- Shadcn Textarea for justification
- Radio buttons for expiration (styled with Shadcn patterns)
- Shadcn Button for submit/cancel
- Criticality info displayed as Badges

**Step 3: Verify**

Run: `bun run dev`, test creating and viewing requests

**Step 4: Commit**

```bash
git add frontend/src/app/requests/
git commit -m "feat(frontend): redesign access requests pages"
```

---

### Task 9: Redesign Approvals Page

**Files:**
- Modify: `frontend/src/app/approvals/page.tsx`

**Step 1: Redesign approvals page**

- Page header: "Pending Approvals" with count Badge
- Approval items in Shadcn Cards with:
  - Avatar + requester name + email
  - Role + Application name as text
  - Justification text
  - Dual approval status indicators (manager + owner) as Badge
  - Approve/Deny Shadcn Buttons (default + destructive variants)
  - Notes input as Shadcn Textarea in collapsible section
- Empty state with Lucide icon + message
- Replace all color tokens

**Step 2: Verify**

Run: `bun run dev`, check approvals page

**Step 3: Commit**

```bash
git add frontend/src/app/approvals/page.tsx
git commit -m "feat(frontend): redesign approvals page"
```

---

### Task 10: Redesign Users Page and User Detail Page

**Files:**
- Modify: `frontend/src/app/users/page.tsx`
- Modify: `frontend/src/app/users/[id]/page.tsx`
- Modify: `frontend/src/components/users/ViewToggle.tsx`
- Modify: `frontend/src/components/users/UserHierarchyView.tsx` (and sub-components)

**Step 1: Redesign users list page**

- Page header with search Input (Shadcn Input with Search icon)
- View toggle using Shadcn Button group (table / hierarchy)
- Table view: Shadcn Table with Avatar + name column, email, department, role Badge, status Badge
- Pagination controls with Shadcn Buttons
- Replace all color tokens

**Step 2: Redesign user detail page**

- Breadcrumb: "Users > User Name"
- Profile Shadcn Card with Avatar (large), name, email, department, job title, admin Badge
- Roles Shadcn Card with Table of role assignments
- Direct reports Card if applicable
- Replace all color tokens

**Step 3: Update hierarchy view components**

- Update ViewToggle, UserHierarchyView, DepartmentSection to use slate+indigo palette
- Use Shadcn Avatar for user items
- Use Shadcn Badge for role/department indicators

**Step 4: Verify**

Run: `bun run dev`, test both table and hierarchy views

**Step 5: Commit**

```bash
git add frontend/src/app/users/ frontend/src/components/users/
git commit -m "feat(frontend): redesign users pages with shadcn components"
```

---

### Task 11: Redesign Audit Log Page

**Files:**
- Modify: `frontend/src/app/audit/page.tsx`

**Step 1: Redesign audit page**

- Page header: "Audit Log" title
- Shadcn Card wrapping Shadcn Table
- Table columns: Timestamp (monospace `font-mono text-xs`), User (Avatar + name), Action (Badge), Resource, Details
- Pagination with Shadcn Buttons
- Admin-only access message if not admin
- Replace all color tokens

**Step 2: Verify**

Run: `bun run dev`, check audit page

**Step 3: Commit**

```bash
git add frontend/src/app/audit/page.tsx
git commit -m "feat(frontend): redesign audit log page"
```

---

### Task 12: Redesign Settings Page

**Files:**
- Modify: `frontend/src/app/settings/page.tsx`

**Step 1: Redesign settings page**

- Page header: "Settings"
- **Profile section**: Shadcn Card with user info displayed using Label + text pairs. Show admin Badge.
- **Linked Accounts section**: Shadcn Card with GitHub username Input, save Button
- Use Shadcn Input, Label, Button throughout
- Replace all color tokens

**Step 2: Verify**

Run: `bun run dev`, test saving settings

**Step 3: Commit**

```bash
git add frontend/src/app/settings/page.tsx
git commit -m "feat(frontend): redesign settings page"
```

---

### Task 13: Redesign Admin Group Scripts Page

**Files:**
- Modify: `frontend/src/app/admin/group-scripts/page.tsx`

**Step 1: Redesign admin group scripts page**

- Page header: "Group Scripts" with admin Badge
- Shadcn Card per script section (Create, Verify, Rollback)
- Code blocks with monospace font, slate-900 bg, copy-to-clipboard Button
- Group list as Shadcn Table
- Replace all color tokens

**Step 2: Verify**

Run: `bun run dev`, check admin page

**Step 3: Commit**

```bash
git add frontend/src/app/admin/
git commit -m "feat(frontend): redesign admin group scripts page"
```

---

### Task 14: Update Workspace Components

**Files:**
- Modify: `frontend/src/components/workspace/GroupCard.tsx`
- Modify: `frontend/src/components/workspace/OrgUnitCard.tsx`
- Modify: `frontend/src/components/workspace/SyncStatusIndicator.tsx`
- Modify remaining workspace components in `frontend/src/components/workspace/`

**Step 1: Update workspace components to new theme**

- Replace emoji icons with Lucide icons
- Use Shadcn Card, Badge, Button throughout
- Update all gray-* to slate-*, blue-* to indigo-*
- Use Shadcn Avatar for user displays

**Step 2: Verify build**

Run: `bun run build`

**Step 3: Commit**

```bash
git add frontend/src/components/workspace/
git commit -m "feat(frontend): update workspace components to new theme"
```

---

### Task 15: Polish and Final Cleanup

**Files:**
- Modify: `frontend/src/app/globals.css` (final cleanup)
- Modify: `frontend/src/app/page.tsx` (root redirect)
- Verify all pages render correctly

**Step 1: Clean up any remaining old CSS classes**

- Remove any leftover `.btn-*`, `.card`, `.input`, `.label`, `.badge-*` references
- Ensure globals.css only has Shadcn CSS variables and base styles
- Check for any remaining `gray-*` or `blue-*` color references and replace

**Step 2: Full build verification**

Run: `bun run build`
Expected: Clean build, no warnings about unused classes or missing imports

**Step 3: Manual smoke test all pages**

Visit each page and verify:
- [ ] `/login` - renders correctly, Google + test login work
- [ ] `/dashboard` - stat cards, my access table, pending approvals
- [ ] `/applications` - list, expand roles, create/edit/delete modals
- [ ] `/requests` - list, filter tabs, cancel
- [ ] `/requests/new` - form, dropdowns, submit
- [ ] `/approvals` - list, approve/deny
- [ ] `/users` - table view, hierarchy view, search, pagination
- [ ] `/users/[id]` - user detail
- [ ] `/audit` - log table, pagination
- [ ] `/settings` - profile, linked accounts, save
- [ ] `/admin/group-scripts` - scripts, copy buttons
- [ ] Sidebar collapse/expand works
- [ ] Sidebar active state highlights correctly
- [ ] Mobile/responsive works reasonably

**Step 4: Final commit**

```bash
git add -A frontend/
git commit -m "feat(frontend): polish and finalize enterprise SaaS redesign"
```

---

## Summary

| Task | Description | Key Files |
|------|-------------|-----------|
| 1 | Shadcn/ui deps + theme config | tailwind.config.ts, globals.css, utils.ts |
| 2 | Install Shadcn/ui components | components/ui/*.tsx (16 files) |
| 3 | Sidebar navigation component | sidebar.tsx, sidebar-context.tsx |
| 4 | Layout restructure | layout.tsx, protected-layout.tsx, remove nav.tsx |
| 5 | Login page redesign | login/page.tsx |
| 6 | Dashboard redesign | dashboard/page.tsx |
| 7 | Applications page redesign | applications/page.tsx |
| 8 | Requests pages redesign | requests/page.tsx, requests/new/page.tsx |
| 9 | Approvals page redesign | approvals/page.tsx |
| 10 | Users pages redesign | users/page.tsx, users/[id]/page.tsx, user components |
| 11 | Audit log redesign | audit/page.tsx |
| 12 | Settings redesign | settings/page.tsx |
| 13 | Admin pages redesign | admin/group-scripts/page.tsx |
| 14 | Workspace components update | components/workspace/*.tsx |
| 15 | Polish and final cleanup | globals.css, smoke test all pages |

**Estimated commits**: 15
**Dependencies**: Tasks must be done in order (1-4 are sequential foundation, 5-14 can be parallelized after 4, 15 is final)
