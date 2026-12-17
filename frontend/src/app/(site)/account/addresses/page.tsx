import { AddressesPanel, AuthGuard } from "@/features/auth";

export default function AddressesPage() {
  return (
    <AuthGuard>
      <AddressesPanel />
    </AuthGuard>
  );
}
