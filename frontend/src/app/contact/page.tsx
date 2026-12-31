import type { Metadata } from "next";
import { FiGithub, FiLinkedin, FiMail, FiMapPin, FiPhone } from "react-icons/fi";
import { SiMedium } from "react-icons/si";
import { ScrollReveal } from "@/components/ScrollReveal";
import { ContactForm } from "@/components/ContactForm";
import { profile } from "@/content/portfolio";
import { pageMetadata } from "@/lib/seo";

export const metadata: Metadata = pageMetadata(
  "Contact",
  "Contact Nikoo Asadnejad, a Senior Software Engineer, backend developer, and software consultant, about engineering roles, architecture work, or technical collaboration.",
  "/contact/",
);

const details = [
  { label: "Email", value: profile.email, href: `mailto:${profile.email}`, icon: FiMail },
  { label: "Phone", value: profile.phone, href: `tel:${profile.phone}`, icon: FiPhone },
  { label: "Location", value: profile.location, icon: FiMapPin },
];

export default function ContactPage() {
  return (
    <>
      <section className="page-hero section">
        <ScrollReveal className="container narrow" effect="rise">
          <p className="eyebrow">Get in touch</p>
          <h1>Let&apos;s discuss the next challenge.</h1>
          <p>I&apos;m interested in ambitious engineering work, thoughtful architecture, and teams that care about quality and impact.</p>
        </ScrollReveal>
      </section>
      <section className="section page-content">
        <div className="container contact-grid">
          <ScrollReveal className="contact-details" effect="rise">
            <h2>Contact details</h2>
            <p>Reach out about a role, a technical problem, or a project where my background may help.</p>
            <div className="detail-list">
              {details.map((detail) => {
                const Icon = detail.icon;
                const body = <><Icon aria-hidden="true" /><span><small>{detail.label}</small><strong>{detail.value}</strong></span></>;
                return detail.href ? <a className="detail-card" href={detail.href} key={detail.label}>{body}</a> : <div className="detail-card" key={detail.label}>{body}</div>;
              })}
            </div>
            <div className="contact-socials" aria-label="Professional profiles">
              <a href={profile.github} target="_blank" rel="noreferrer"><FiGithub aria-hidden="true" /> GitHub</a>
              <a href={profile.linkedin} target="_blank" rel="noreferrer"><FiLinkedin aria-hidden="true" /> LinkedIn</a>
              <a href={profile.medium} target="_blank" rel="noreferrer"><SiMedium aria-hidden="true" /> Medium</a>
            </div>
          </ScrollReveal>
          <ScrollReveal className="form-panel" effect="rise" delay={100}>
            <p className="eyebrow">Send a message</p>
            <h2>Tell me what you&apos;re working on</h2>
            <ContactForm />
          </ScrollReveal>
        </div>
      </section>
    </>
  );
}
