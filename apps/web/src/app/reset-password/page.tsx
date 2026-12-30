import { AuthPage } from "../../components/workspace/auth-page";
import { PasswordRecovery } from "../../components/workspace/password-recovery";

export default function ResetPasswordPage() {
  return (
    <AuthPage>
      <PasswordRecovery reset />
    </AuthPage>
  );
}
