
import {
  MapPin,
  Clock,
  CalendarDays,
  Heart,
  MessageCircle,
} from "lucide-react";

import type { Template } from "./data";

interface InvitationContentProps {
  template: Template;
  transparentBackground?: boolean;
}

export default function InvitationContent({
  template,
  transparentBackground = false,
}: InvitationContentProps) {
  const { content } = template;

  return (
    <div
      className="relative h-full w-full overflow-y-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
      style={{
        backgroundColor: transparentBackground
          ? "transparent"
          : template.background,
        color: transparentBackground
          ? "#49383D"
          : template.accent,
      }}
    >
      {/* OPENING */}
      <section className="flex min-h-[520px] flex-col items-center justify-center px-6 py-16 text-center">
        <p className="mb-6 text-xs uppercase tracking-[0.35em]">
          The Wedding Of
        </p>

        <h1 className="font-serif text-4xl leading-tight">
          {content.groom.nickname}

          <span className="my-2 block text-2xl">
            &
          </span>

          {content.bride.nickname}
        </h1>

        <div className="my-8 h-px w-16 bg-current opacity-50" />

        <p className="text-sm tracking-widest">
          {content.weddingDate.day}
        </p>

        <p className="mt-2 font-serif text-lg">
          {content.weddingDate.date}
        </p>
      </section>

      {/* COUPLE */}
      <section className="px-6 py-14 text-center">
        <Heart className="mx-auto mb-5 h-6 w-6" />

        <p className="mb-8 text-sm leading-7">
          Dengan memohon rahmat dan ridho Tuhan Yang Maha Esa,
          kami bermaksud menyelenggarakan pernikahan putra-putri kami.
        </p>

        <div className="space-y-8">
          <div>
            <h2 className="font-serif text-3xl">
              {content.groom.fullName}
            </h2>

            <p className="mt-2 text-xs leading-6">
              Putra dari
              <br />
              {content.groom.parents}
            </p>
          </div>

          <p className="font-serif text-2xl">
            &
          </p>

          <div>
            <h2 className="font-serif text-3xl">
              {content.bride.fullName}
            </h2>

            <p className="mt-2 text-xs leading-6">
              Putri dari
              <br />
              {content.bride.parents}
            </p>
          </div>
        </div>
      </section>

      {/* OUR STORY */}
      <section className="px-6 py-14 text-center">
        <p className="mb-5 text-xs uppercase tracking-[0.3em]">
          Our Story
        </p>

        <p className="text-sm leading-8">
          {content.story}
        </p>

        <p className="mt-8 font-serif text-lg italic leading-8">
          “{content.quote}”
        </p>
      </section>

      {/* SAVE THE DATE */}
      <section className="px-6 py-14 text-center">
        <CalendarDays className="mx-auto mb-5 h-6 w-6" />

        <p className="mb-3 text-xs uppercase tracking-[0.3em]">
          Save The Date
        </p>

        <h2 className="font-serif text-3xl">
          {content.weddingDate.date}
        </h2>

        <p className="mt-3 text-sm">
          {content.weddingDate.day}
        </p>
      </section>

      {/* WEDDING EVENTS */}
      <section className="space-y-8 px-6 py-14 text-center">
        <p className="text-xs uppercase tracking-[0.3em]">
          Wedding Events
        </p>

        {[content.ceremony, content.reception].map(
          (event, index) => (
            <div
              key={index}
              className="border border-current/20 bg-white/35 px-5 py-8 backdrop-blur-sm"
            >
              <h3 className="font-serif text-2xl">
                {event.title}
              </h3>

              <div className="mt-5 space-y-4 text-sm">
                <div className="flex items-center justify-center gap-2">
                  <CalendarDays className="h-4 w-4" />
                  <span>{content.weddingDate.date}</span>
                </div>

                <div className="flex items-center justify-center gap-2">
                  <Clock className="h-4 w-4" />
                  <span>{event.time}</span>
                </div>

                <div className="flex items-center justify-center gap-2">
                  <MapPin className="h-4 w-4" />
                  <span>{event.venue}</span>
                </div>

                <p className="leading-6">
                  {event.address}
                </p>
              </div>

              {index === 0 && content.ceremony.mapsUrl && (
                <a
                  href={content.ceremony.mapsUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="mt-6 inline-block border border-current px-5 py-2 text-xs transition hover:bg-white/50"
                >
                  View Location
                </a>
              )}
            </div>
          ),
        )}
      </section>

      {/* RSVP */}
      <section className="px-6 py-14 text-center">
        <Heart className="mx-auto mb-5 h-6 w-6" />

        <h2 className="font-serif text-3xl">
          RSVP
        </h2>

        <p className="mt-4 text-sm leading-7">
          Merupakan suatu kehormatan bagi kami apabila Anda
          berkenan hadir untuk memberikan doa dan restu.
        </p>

        <p className="mt-5 text-xs">
          Mohon konfirmasi kehadiran sebelum{" "}
          {content.rsvp.deadline}.
        </p>

        <a
          href={`https://wa.me/${content.rsvp.phone.replace(/\D/g, "")}`}
          target="_blank"
          rel="noreferrer"
          className="mt-7 inline-flex items-center gap-2 border border-current px-6 py-3 text-sm transition hover:bg-white/50"
        >
          <MessageCircle className="h-4 w-4" />
          Confirm Attendance
        </a>
      </section>

      {/* CLOSING */}
      <section className="flex min-h-[350px] flex-col items-center justify-center px-6 py-16 text-center">
        <Heart className="mb-6 h-7 w-7" />

        <p className="font-serif text-3xl">
          {content.groom.nickname} & {content.bride.nickname}
        </p>

        <p className="mt-5 text-sm leading-7">
          Terima kasih atas doa dan kehadiran Anda.
          <br />
          Sampai bertemu di hari bahagia kami.
        </p>
      </section>
    </div>
  );
}
