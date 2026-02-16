# Frontend Redesign: Enterprise SaaS

**Date**: 2026-02-15
**Status**: Approved

## Goal

Transform the Gatekeeper frontend from a functional prototype into a polished, professional enterprise SaaS product. The redesign maintains all existing functionality while upgrading the visual design, component quality, and user experience.

## Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Product feel | Enterprise SaaS | Okta/Datadog/Cloudflare tier. Trust and authority. |
| Navigation | Collapsible sidebar | Scalable, standard for enterprise dashboards |
| UI Library | Shadcn/ui | Copy-paste Radix+Tailwind components, full code ownership |
| Color palette | Slate + indigo accents | Cool, professional, authoritative |

## Color System

- **Background**: slate-50 page, white cards
- **Primary**: indigo-600 actions, indigo-50 active backgrounds
- **Text**: slate-900 headings, slate-600 body, slate-400 muted
- **Borders**: slate-200 cards/dividers
- **Status badges**: green (approved), amber (pending), red (denied/critical), orange (sensitive)
- **Sidebar**: white background, slate-100 hover, indigo-50 active with indigo-600 left border accent

## Navigation Structure

Collapsible sidebar (240px expanded / 64px collapsed):

**Main section:**
- Dashboard (LayoutDashboard icon)
- Applications (AppWindow icon)
- Access Requests (KeyRound icon)
- Approvals (CheckCircle icon)
- Users (Users icon)
- Audit Log (ScrollText icon)

**Admin section (bottom, separated by divider):**
- Group Scripts (Terminal icon)
- Settings (Settings icon)

**Footer:**
- User avatar + name + dropdown (profile, logout)
- Collapse/expand toggle

**Active state**: indigo-600 left border bar + indigo-600 text/icon + indigo-50 background

## Component Library: Shadcn/ui

Components to install and use:
- Button (default, destructive, outline, ghost, secondary variants)
- Card (with CardHeader, CardContent, CardFooter)
- Table (with proper thead/tbody styling)
- Dialog (replacing hand-built modals)
- DropdownMenu (user menu, action menus)
- Badge (with custom status variants)
- Input, Textarea, Select, Checkbox, Label
- Tooltip (collapsed nav items, truncated text)
- Separator (section dividers)
- Avatar (user initials/photos)
- Sheet (mobile sidebar)
- Skeleton (loading states)

## Layout Structure

```
+--sidebar--+--------main content area--------+
|  logo     |  breadcrumbs                     |
|           |  page title + description + CTA  |
|  nav      |                                  |
|  items    |  content (max-w-7xl centered)    |
|           |                                  |
|  ---      |                                  |
|  admin    |                                  |
|  user     |                                  |
+-----------+----------------------------------+
```

## Typography

- Font: Inter (unchanged)
- Page titles: text-2xl font-semibold tracking-tight text-slate-900
- Section titles: text-lg font-semibold text-slate-900
- Body: text-sm text-slate-600
- Labels: text-sm font-medium text-slate-700
- Muted/captions: text-xs text-slate-400
- Monospace (audit, IDs): font-mono text-xs

## Page-Level Changes

### Dashboard
- Stat cards with subtle icon in top-right corner, large number, label below
- "My Access" section as a proper card with table
- "Pending Approvals" as a card with list items
- Quick actions row (Request Access, View Applications)

### Applications
- Better card layout with criticality badge prominently displayed
- Expandable roles section with cleaner styling
- Admin "Add" button as primary CTA in page header (not inline)
- Edit/delete in dropdown menu per card

### Access Requests
- Status filter tabs (All, Pending, Approved, Denied)
- Request cards with clear status badge, timestamps, and actions
- "New Request" as primary CTA in page header

### Approvals
- Clean list with avatar, request details, and approve/deny actions
- Dual approval progress indicator

### Users
- Table with avatar, name, email, department, role badge, status
- Keep table + hierarchy toggle
- Search input in page header

### Audit Log
- Monospace timestamps
- Better log entry formatting with user avatar and action description
- Filter controls

### Settings
- Grouped sections in cards
- Profile info, linked accounts, preferences

### Login
- Centered card with logo, title, Google sign-in button
- Clean, minimal, professional

## Files Changed

All existing pages and components will be updated. New files:
- Shadcn/ui component files in `src/components/ui/`
- `src/components/sidebar.tsx` (new sidebar navigation)
- `src/lib/utils.ts` (Shadcn cn() helper)
- Updated `globals.css` with Shadcn CSS variables
- Updated `tailwind.config.ts` with Shadcn theme extension
