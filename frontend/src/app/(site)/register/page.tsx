import { RegisterForm } from "@/features/auth";

export default function RegisterPage() {
  return (
    <main className="mx-auto flex min-h-[calc(100vh-4.5rem)] w-full max-w-6xl items-center justify-center px-6 py-12 sm:px-10">
      <RegisterForm />
    </main>
  );
}
