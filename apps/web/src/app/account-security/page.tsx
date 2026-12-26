import { AuthHeader } from "../../components/workspace/auth-page";
import { NotificationSettings } from "../../components/workspace/notification-settings";
import { AccountSecurity } from "../../components/workspace/account-security";

export default function AccountSecurityPage() {
  return (
    <>
      <AuthHeader />
      <AccountSecurity />
      <div className="account-security">
        <NotificationSettings />
      </div>
    </>
  );
}
