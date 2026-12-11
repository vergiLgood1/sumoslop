import { Button } from '@/components/ui/button';

export function App() {
  return (
    <main className="flex min-h-svh items-center justify-center bg-background text-foreground">
      <div className="space-y-3 text-center">
        <h1 className="text-2xl font-semibold">Sumoslop</h1>
        <p className="text-muted-foreground">Scaffold is alive. Router lands next.</p>
        <Button>Tombol uji</Button>
      </div>
    </main>
  );
}
