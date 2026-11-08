
import { useState } from "react";
import { Link, useParams } from "react-router";
import {
  ArrowLeft,
  Monitor,
  Smartphone,
} from "lucide-react";

import { templates } from "../components/Template/data";
import InvitationContent from "../components/Template/InvitationContent";

type PreviewMode = "mobile" | "desktop";
type CoverPhase = "cover" | "opening" | "opened";

function TemplateImage({
  src,
  alt,
  background,
}: {
  src?: string;
  alt: string;
  background: string;
}) {
  return (
    <div
      className="relative h-full min-h-0 flex-1 overflow-hidden"
      style={{ backgroundColor: background }}
    >
      {src ? (
        <img
          src={src}
          alt={alt}
          className="absolute inset-0 h-full w-full object-cover"
        />
      ) : (
        <div className="flex h-full items-center justify-center">
          <span className="text-xs text-[#806D70]">
            Image unavailable
          </span>
        </div>
      )}
    </div>
  );
}

/* ================================
   DESKTOP PREVIEW
================================ */

function DesktopPreview({
  template,
}: {
  template: (typeof templates)[number];
}) {
  const invitation = (
    <div className="h-full min-w-0 flex-[0.9]">
      <InvitationContent template={template} />
    </div>
  );

  const groom = (
    <TemplateImage
      src={template.images.groom}
      alt="Groom"
      background={template.background}
    />
  );

  const bride = (
    <TemplateImage
      src={template.images.bride}
      alt="Bride"
      background={template.background}
    />
  );

  const couple = (
    <TemplateImage
      src={template.images.couple}
      alt="Wedding couple"
      background={template.background}
    />
  );

  return (
    <div className="flex h-full w-full overflow-hidden">
      {template.layout === "center" && (
        <>
          {groom}
          {invitation}
          {bride}
        </>
      )}

      {template.layout === "left" && (
        <>
          {invitation}
          {couple}
        </>
      )}

      {template.layout === "right" && (
        <>
          {couple}
          {invitation}
        </>
      )}
    </div>
  );
}

/* ================================
   MOBILE PREVIEW
================================ */

function MobilePreview({
  template,
}: {
  template: (typeof templates)[number];
}) {
  return (
    <div className="relative h-full w-full overflow-hidden rounded-[24px]">
      {/* Background Image */}
      {template.layout === "center" ? (
        <div className="absolute inset-0 grid grid-cols-2">
          <TemplateImage
            src={template.images.groom}
            alt="Groom"
            background={template.background}
          />

          <TemplateImage
            src={template.images.bride}
            alt="Bride"
            background={template.background}
          />
        </div>
      ) : (
        <div className="absolute inset-0">
          <TemplateImage
            src={template.images.couple}
            alt="Wedding couple"
            background={template.background}
          />
        </div>
      )}

      {/* Transparent Invitation */}
      <div className="absolute inset-0 overflow-hidden rounded-[24px] bg-[#FFF9F6]/75 backdrop-blur-[4px]">
        <InvitationContent
          template={template}
          transparentBackground
        />
      </div>
    </div>
  );
}

/* ================================
   INVITATION COVER
================================ */

function InvitationCover({
  template,
  phase,
  onOpen,
  onOpened,
}: {
  template: (typeof templates)[number];
  phase: CoverPhase;
  onOpen: () => void;
  onOpened: () => void;
}) {
  const coverImage =
    template.images.couple ??
    template.images.bride ??
    template.images.groom;

  return (
    <div
      onTransitionEnd={(event) => {
        if (
          event.target === event.currentTarget &&
          event.propertyName === "opacity" &&
          phase === "opening"
        ) {
          onOpened();
        }
      }}
      className={`absolute inset-0 z-40 flex items-center justify-center overflow-hidden transition-all duration-700 ease-in-out ${
        phase === "opening"
          ? "pointer-events-none scale-110 opacity-0"
          : "scale-100 opacity-100"
      }`}
      style={{
        backgroundColor: template.background,
      }}
    >
      {/* Cover Background */}
      {coverImage && (
        <img
          src={coverImage}
          alt="Wedding cover"
          className="absolute inset-0 h-full w-full object-cover"
        />
      )}

      <div className="absolute inset-0 bg-black/35" />

      {/* Cover Content */}
      <div className="relative mx-5 flex min-h-[75%] w-full max-w-md flex-col items-center justify-center border border-white/60 px-8 py-12 text-center text-white shadow-2xl sm:px-12">
        <div className="absolute inset-3 border border-white/30" />

        <div className="relative z-10">
          <p className="text-[10px] uppercase tracking-[0.4em]">
            Wedding Invitation
          </p>

          <div className="mx-auto my-7 h-px w-12 bg-white/80" />

          <p className="font-serif text-4xl italic sm:text-5xl">
            {template.content.groom.nickname}
          </p>

          <p className="my-2 font-serif text-2xl">&</p>

          <p className="font-serif text-4xl italic sm:text-5xl">
            {template.content.bride.nickname}
          </p>

          <div className="mx-auto my-7 h-px w-12 bg-white/80" />

          <p className="text-xs tracking-[0.25em]">
            {template.content.weddingDate.day.toUpperCase()},{" "}
            {template.content.weddingDate.date.toUpperCase()}
          </p>

          <p className="mt-2 text-xs tracking-wider">
            {template.content.ceremony.venue}
          </p>

          <button
            type="button"
            onClick={onOpen}
            disabled={phase !== "cover"}
            className="mt-10 border border-white px-8 py-3 text-[10px] uppercase tracking-[0.25em] transition duration-300 hover:bg-white hover:text-[#72545B] disabled:opacity-50"
          >
            Open Invitation
          </button>
        </div>
      </div>

      <p className="absolute bottom-6 text-[9px] uppercase tracking-[0.3em] text-white/80">
        By Wedly
      </p>
    </div>
  );
}

/* ================================
   MAIN TEMPLATE PREVIEW
================================ */

export default function TemplatePreview() {
  const { id } = useParams();

  const [mode, setMode] = useState<PreviewMode>("desktop");

  const [coverPhase, setCoverPhase] =
    useState<CoverPhase>("cover");

  const template = templates.find((item) => item.id === id);

  if (!template) {
    return (
      <main className="flex min-h-screen flex-col items-center justify-center bg-[#FFF9F6] px-6 text-center">
        <h1 className="font-serif text-3xl text-[#72545B]">
          Template Not Found
        </h1>

        <p className="mt-3 text-sm text-[#806D70]">
          Template yang kamu cari tidak tersedia.
        </p>

        <Link
          to="/templates"
          className="mt-6 text-sm font-medium text-[#A66F7B] hover:underline"
        >
          Back to Templates
        </Link>
      </main>
    );
  }

  return (
    <main className="min-h-screen bg-[#F7F1EE]">
      {/* TOOLBAR */}
      <header className="sticky top-0 z-30 flex min-h-16 items-center justify-between border-b border-[#EDE2DF] bg-[#FFFDFC]/95 px-4 backdrop-blur sm:px-8">
        <Link
          to={`/templates/${template.id}`}
          className="flex items-center gap-2 text-sm text-[#72545B] transition hover:text-[#A66F7B]"
        >
          <ArrowLeft size={17} />

          <span className="hidden sm:inline">
            Back to Detail
          </span>

          <span className="sm:hidden">
            Back
          </span>
        </Link>

        <div className="font-serif text-lg text-[#72545B]">
          Wedly
        </div>

        {/* Preview Mode Switch */}
        <div className="flex items-center gap-1 rounded-lg bg-[#F5ECE9] p-1">
          <button
            type="button"
            onClick={() => setMode("mobile")}
            aria-label="Mobile preview"
            className={`flex items-center gap-2 rounded-md px-3 py-2 text-xs transition ${
              mode === "mobile"
                ? "bg-white text-[#A66F7B] shadow-sm"
                : "text-[#806D70] hover:text-[#72545B]"
            }`}
          >
            <Smartphone size={16} />

            <span className="hidden sm:inline">
              Mobile
            </span>
          </button>

          <button
            type="button"
            onClick={() => setMode("desktop")}
            aria-label="Desktop preview"
            className={`flex items-center gap-2 rounded-md px-3 py-2 text-xs transition ${
              mode === "desktop"
                ? "bg-white text-[#A66F7B] shadow-sm"
                : "text-[#806D70] hover:text-[#72545B]"
            }`}
          >
            <Monitor size={16} />

            <span className="hidden sm:inline">
              Desktop
            </span>
          </button>
        </div>
      </header>

      {/* PREVIEW AREA */}
      <section className="relative isolate flex min-h-[calc(100vh-64px)] flex-col items-center justify-center overflow-hidden px-4 py-8 sm:px-8">
        <div className="mb-6 text-center">
          <p className="text-[10px] uppercase tracking-[0.25em] text-[#A66F7B]">
            Live Preview
          </p>

          <h1 className="mt-2 font-serif text-2xl text-[#72545B]">
            {template.name}
          </h1>
        </div>

        {/* DESKTOP */}
        {mode === "desktop" ? (
          <div className="relative w-full max-w-[1100px] overflow-hidden rounded-xl bg-white shadow-2xl">
            <div className="relative h-[min(65vh,650px)] min-h-[450px]">
              <DesktopPreview template={template} />

              {coverPhase !== "opened" && (
                <InvitationCover
                  template={template}
                  phase={coverPhase}
                  onOpen={() => setCoverPhase("opening")}
                  onOpened={() => setCoverPhase("opened")}
                />
              )}
            </div>
          </div>
        ) : (
          /* MOBILE */
          <div className="rounded-[32px] border-[8px] border-[#302A2B] bg-[#302A2B] p-1 shadow-2xl">
            <div className="relative h-[min(680px,calc(100vh-220px))] min-h-[450px] w-[320px] overflow-hidden rounded-[26px] bg-white">
              {/* Phone Notch */}
              <div className="absolute left-1/2 top-2 z-20 h-5 w-20 -translate-x-1/2 rounded-full bg-[#302A2B]" />

              <MobilePreview template={template} />

              {coverPhase !== "opened" && (
                <InvitationCover
                  template={template}
                  phase={coverPhase}
                  onOpen={() => setCoverPhase("opening")}
                  onOpened={() => setCoverPhase("opened")}
                />
              )}
            </div>
          </div>
        )}

        <p className="mt-6 text-center text-xs text-[#806D70]">
          Preview tampilan {mode === "mobile" ? "mobile" : "desktop"} untuk{" "}
          {template.name}
        </p>
      </section>
    </main>
  );
}
