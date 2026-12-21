import { DEMO_LABEL, REQUEST_ID, SOURCE_ID, VERIFICATION_FEED } from "../../content/demo";
import { Icon } from "../icon";

const SUMMARY = [
  { label: "Collection", value: `${SOURCE_ID} · 200 photos` },
  { label: "Recipient", value: "Wedding client" },
  { label: "Access", value: "Private link" },
  { label: "Expiration", value: "7 days" },
];

export function ReceiptPreview({ onClose }: { onClose: () => void }) {
  return (
    <div className="receipt" role="dialog" aria-label={`Delivery ${REQUEST_ID}`}>
      <div className="receipt-head">
        <div>
          <p className="receipt-eyebrow">Client delivery · {DEMO_LABEL}</p>
          <p className="receipt-title">{REQUEST_ID}</p>
        </div>
        <button type="button" className="receipt-close" onClick={onClose}>
          <span className="sr-only">Close delivery preview</span>
          <Icon name="close" size={18} />
        </button>
      </div>
      <dl className="receipt-summary">
        {SUMMARY.map((item) => (
          <div key={item.label}>
            <dt>{item.label}</dt>
            <dd>{item.value}</dd>
          </div>
        ))}
      </dl>
      <ul className="receipt-checks">
        {VERIFICATION_FEED.map((row, index) => (
          <li key={index} data-tone={row.tone}>
            <span>{row.system}</span>
            <span>{row.check}</span>
            <strong>{row.result}</strong>
          </li>
        ))}
      </ul>
      <p className="receipt-limit">
        This sample delivery shows the permissions available to the recipient.
      </p>
    </div>
  );
}
