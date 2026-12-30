import { AuthPage } from "../../components/workspace/auth-page";
import { TokenAction } from "../../components/workspace/token-action";
export default function VerifyEmailPage() {
  return (
    <AuthPage>
      <TokenAction kind="verify" />
    </AuthPage>
  );
}
