
import type { Template } from "../Template/data";
import InvitationContent from "../Template/InvitationContent";
interface PreviewProps {
  template: Template;
}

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
      className="relative min-h-0 min-w-0 flex-1 overflow-hidden"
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

function Preview({ template }: PreviewProps) {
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
    <div className="relative min-h-[520px] overflow-hidden rounded-xl bg-white shadow-[0_20px_50px_rgba(70,50,50,0.15)]">
      <div className="flex h-[520px] w-full overflow-hidden">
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
    </div>
  );
}

export default Preview;
