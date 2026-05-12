export function ForbiddenPage() {
  return (
    <div className="flex min-h-80 flex-col items-center justify-center gap-2 text-center">
      <h1 className="text-2xl font-semibold text-slate-950">403</h1>
      <p className="text-sm text-slate-500">当前账号没有访问该页面的权限。</p>
    </div>
  )
}

