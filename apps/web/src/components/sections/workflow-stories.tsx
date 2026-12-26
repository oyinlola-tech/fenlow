import Link from "next/link";
import { MediaIllustration } from "../hero/media-illustration";
import { Icon } from "../icon";

const stories = [
  {
    title: "Deliver a client gallery",
    text: "Share a private link with preview and original download permissions.",
    image: 0,
    href: "/product/delivery",
    action: "Explore deliveries",
  },
  {
    title: "Collect original files",
    text: "Request footage and photos from clients through a scoped upload link.",
    image: 2,
    href: "/product/upload-requests",
    action: "Explore requests",
  },
  {
    title: "Work with your studio",
    text: "Bring media, collections and team conversations into one workspace.",
    image: 1,
    href: "/workspace",
    action: "Open workspace",
  },
];

export function WorkflowStories() {
  return (
    <section className="workflow-stories shell" aria-labelledby="workflow-title">
      <p className="console-kicker">Creative workflows</p>
      <h2 className="text-h2" id="workflow-title">
        From studio to client.
      </h2>
      <div className="workflow-story-grid">
        {stories.map((story) => (
          <article key={story.title}>
            <MediaIllustration variant={story.image} />
            <div>
              <h3>{story.title}</h3>
              <p>{story.text}</p>
              <Link href={story.href}>
                {story.action} <Icon name="arrow" size={16} />
              </Link>
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}
