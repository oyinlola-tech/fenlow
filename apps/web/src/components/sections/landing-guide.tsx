import Link from "next/link";

const steps = [
  {
    title: "Create a workspace",
    text: "Invite your creative team and choose who can access the workspace.",
  },
  { title: "Organize originals", text: "Group photos and video into folders and collections." },
  {
    title: "Deliver to clients",
    text: "Share a private link for clients to preview and download their files.",
  },
];

const questions = [
  {
    question: "Do clients need an account?",
    answer: "The planned delivery and upload request flows use private guest links.",
  },
  {
    question: "What does the workspace trial include?",
    answer:
      "New workspaces have a 30-day trial with up to five members and 2 GB of planned storage capacity.",
  },
  {
    question: "Can clients upload files?",
    answer: "Upload requests are designed to let clients send files through a scoped guest link.",
  },
];

export function LandingGuide() {
  return (
    <section className="landing-guide" id="how-it-works">
      <div className="landing-guide-inner">
        <p className="console-kicker">How Fenlow works</p>
        <h2>From camera to client</h2>
        <div className="landing-guide-grid">
          {steps.map((step, index) => (
            <article key={step.title}>
              <span>0{index + 1}</span>
              <h3>{step.title}</h3>
              <p>{step.text}</p>
            </article>
          ))}
        </div>
        <h2>Questions and answers</h2>
        <div className="landing-questions">
          {questions.map((item) => (
            <details key={item.question}>
              <summary>{item.question}</summary>
              <p>{item.answer}</p>
            </details>
          ))}
        </div>
        <Link href="/workspace" className="btn btn-primary btn-sm">
          Create a workspace
        </Link>
      </div>
    </section>
  );
}
