import { AuthPage } from "../../components/workspace/auth-page";
import { PasswordRecovery } from "../../components/workspace/password-recovery";

export default function ResendVerificationPage() {
  return (
    <AuthPage>
      <PasswordRecovery verification />
    </AuthPage>
  );
}
