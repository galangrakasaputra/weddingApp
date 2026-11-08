
import { Link } from "react-router";
import { ArrowUpRight } from "lucide-react";
import type { Template } from "./data";

interface CardProps {
  template: Template;
}

function InvitationContent({ template }: { template: Template }) {
  return (
    <div
      className="relative flex h-full w-full flex-col items-center justify-center overflow-hidden bg-[#FFFDFC] px-3 py-5 text-center"
      style={{ color: template.accent }}
    >
      <div className="pointer-events-none absolute inset-1.5 border border-current/20" />

      <span className="relative text-[7px] uppercase tracking-[0.2em]">
        The Wedding Of
      </span>

      <div className="relative my-4 flex h-14 w-14 items-center justify-center rounded-full border border-current/30">
        <div className="flex h-12 w-12 items-center justify-center rounded-full border border-current/20">
          <span className="font-serif text-lg italic">A & B</span>
        </div>
      </div>

      <h3 className="relative font-serif text-base italic leading-tight">
        Amelia & Benjamin
      </h3>

      <div className="relative my-3 h-px w-7 bg-current" />

      <p className="relative text-[7px] uppercase tracking-[0.2em]">
        Saturday
      </p>

      <p className="relative mt-1 text-[8px] font-medium tracking-widest">
        20 . 12 . 2026
      </p>

      <span className="relative mt-4 text-[7px] uppercase tracking-[0.15em]">
        You're Invited
      </span>
    </div>
  );
}

function TemplateImage({
  src,
  alt,
  position = "center",
}: {
  src?: string;
  alt: string;
  position?: string;
}) {
  return (
    <div className="relative h-full min-w-0 flex-1 overflow-hidden bg-[#E9DAD6]">
      {src && (
        <img
          src={src}
          alt={alt}
          loading="lazy"
          className="absolute inset-0 h-full w-full object-cover"
          style={{ objectPosition: position }}
          onError={(event) => {
            event.currentTarget.style.display = "none";
          }}
        />
      )}
    </div>
  );
}

function TemplateLayout({ template }: { template: Template }) {
  const { layout, images } = template;

  if (layout === "center") {
    return (
      <div className="flex h-full w-full items-stretch">
        <TemplateImage
          src={images.groom}
          alt="Groom portrait"
          position="center"
        />

        <div className="relative z-10 flex h-full w-[42%] shrink-0 items-center justify-center shadow-xl">
          <InvitationContent template={template} />
        </div>

        <TemplateImage
          src={images.bride}
          alt="Bride portrait"
          position="center"
        />
      </div>
    );
  }

  if (layout === "left") {
    return (
      <div className="flex h-full w-full items-stretch">
        <div className="relative z-10 flex h-full w-[42%] shrink-0 items-center justify-center shadow-xl">
          <InvitationContent template={template} />
        </div>

        <TemplateImage
          src={images.couple}
          alt="Bride and groom together"
          position="center"
        />
      </div>
    );
  }

  return (
    <div className="flex h-full w-full items-stretch">
      <TemplateImage
        src={images.couple}
        alt="Bride and groom together"
        position="center"
      />

      <div className="relative z-10 flex h-full w-[42%] shrink-0 items-center justify-center shadow-xl">
        <InvitationContent template={template} />
      </div>
    </div>
  );
}

function Card({ template }: CardProps) {
  return (
    <article className="group overflow-hidden rounded-xl border border-[#F0E4E5] bg-[#FFFDFC] transition-all duration-500 hover:-translate-y-1 hover:border-[#E9C6CB] hover:shadow-[0_18px_45px_rgba(114,84,91,0.10)]">
      {/* Template Preview */}
      <Link
        to={`/templates/${template.id}`}
        aria-label={`View ${template.name} template`}
        className="relative block h-[360px] overflow-hidden"
        style={{ background: template.background }}
      >
        <div className="absolute inset-0 transition-transform duration-500 group-hover:scale-[1.02]">
          <TemplateLayout template={template} />
        </div>

        <span className="absolute bottom-4 right-4 z-20 rounded-full border border-white/50 bg-white/80 px-3 py-1.5 text-[10px] font-medium tracking-wide text-[#72545B] backdrop-blur-sm">
          Live Preview
        </span>
      </Link>

      {/* Template Information */}
      <div className="p-5 sm:p-6">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <span className="text-[10px] font-semibold uppercase tracking-[0.18em] text-[#C9798B]">
              {template.category}
            </span>

            <h3 className="mt-2 font-serif text-xl text-[#72545B] transition-colors duration-300 group-hover:text-[#C9798B]">
              {template.name}
            </h3>
          </div>

          <span className="shrink-0 pt-5 text-sm font-semibold text-[#A66F7B]">
            Rp{template.price.toLocaleString("id-ID")}
          </span>
        </div>

        <p className="mt-3 line-clamp-2 text-sm leading-7 text-[#806D70]">
          {template.description}
        </p>

        <Link
          to={`/templates/${template.id}`}
          className="mt-6 flex items-center justify-between border-t border-[#F0E4E5] pt-4 text-sm font-semibold text-[#806D70] transition-colors duration-300 hover:text-[#C9798B]"
        >
          View Template

          <span className="flex h-8 w-8 items-center justify-center rounded-full border border-[#F0D9DE] transition-all duration-300 group-hover:border-[#E9A5B2] group-hover:bg-[#FFF1F3]">
            <ArrowUpRight
              size={16}
              className="transition-transform duration-300 group-hover:-translate-y-0.5 group-hover:translate-x-0.5"
            />
          </span>
        </Link>
      </div>
    </article>
  );
}

export default Card;