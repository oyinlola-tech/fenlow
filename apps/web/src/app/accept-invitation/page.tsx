import { AuthPage } from "../../components/workspace/auth-page";
import { TokenAction } from "../../components/workspace/token-action";
export default function AcceptInvitationPage() {
  return (
    <AuthPage>
      <TokenAction kind="invite" />
    </AuthPage>
  );
}
