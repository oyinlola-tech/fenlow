import { AuthPage } from "../../components/workspace/auth-page";
import { PasswordRecovery } from "../../components/workspace/password-recovery";

export default function ForgotPasswordPage() {
  return (
    <AuthPage>
      <PasswordRecovery />
    </AuthPage>
  );
}
