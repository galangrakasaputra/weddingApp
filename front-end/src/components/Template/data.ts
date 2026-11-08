
export type TemplateLayout = "center" | "left" | "right";

export interface WeddingContent {
  groom: {
    nickname: string;
    fullName: string;
    parents: string;
  };
  bride: {
    nickname: string;
    fullName: string;
    parents: string;
  };
  weddingDate: {
    day: string;
    date: string;
    time: string;
  };
  ceremony: {
    title: string;
    time: string;
    venue: string;
    address: string;
    mapsUrl: string;
  };
  reception: {
    title: string;
    time: string;
    venue: string;
    address: string;
  };
  story: string;
  quote: string;
  rsvp: {
    deadline: string;
    contactName: string;
    phone: string;
  };
}

export interface Template {
  id: string;
  name: string;
  category: string;
  price: number;
  description: string;
  background: string;
  accent: string;
  layout: TemplateLayout;
  images: {
    groom?: string;
    bride?: string;
    couple?: string;
  };
  content: WeddingContent;
  features: string[];
}

export const templates: Template[] = [
  {
    id: "eternal-love",
    name: "Eternal Love",
    category: "Elegant",
    price: 99000,
    description:
      "Desain elegan dengan undangan di tengah dan foto kedua pengantin di sisi kiri dan kanan.",
    background: "#E8D8C8",
    accent: "#795B48",
    layout: "center",
    images: {
      groom: "/images/templates/eternal-groom.jpg",
      bride: "/images/templates/eternal-bride.jpg",
    },
    content: {
      groom: {
        nickname: "Adrian",
        fullName: "Adrian Pratama, S.Kom.",
        parents: "Bapak Budi Santoso & Ibu Rina Lestari",
      },
      bride: {
        nickname: "Clara",
        fullName: "Clara Putri Maharani, S.E.",
        parents: "Bapak Andi Wijaya & Ibu Sinta Permata",
      },
      weddingDate: {
        day: "Minggu",
        date: "20 Desember 2026",
        time: "08.00 - 10.00 WIB",
      },
      ceremony: {
        title: "Akad Nikah",
        time: "08.00 - 10.00 WIB",
        venue: "Gedung Graha Puspa",
        address: "Jl. Ciumbuleuit No. 100, Bandung",
        mapsUrl: "https://maps.google.com/?q=Gedung+Graha+Puspa+Bandung",
      },
      reception: {
        title: "Resepsi Pernikahan",
        time: "11.00 - 14.00 WIB",
        venue: "Gedung Graha Puspa",
        address: "Jl. Ciumbuleuit No. 100, Bandung",
      },
      story:
        "Berawal dari pertemuan sederhana, kami menemukan seseorang yang membuat setiap perjalanan terasa lebih berarti. Kini, kami memilih untuk melangkah bersama dalam sebuah ikatan suci.",
      quote:
        "And among His signs is that He created for you spouses from among yourselves so that you may find comfort in them.",
      rsvp: {
        deadline: "15 Desember 2026",
        contactName: "Adrian",
        phone: "0812-3456-7890",
      },
    },
    features: [
      "Responsive Design",
      "Wedding Gallery",
      "Event Information",
      "Digital RSVP",
    ],
  },

  {
    id: "modern-romance",
    name: "Modern Romance",
    category: "Modern",
    price: 89000,
    description:
      "Desain modern dengan undangan di sebelah kiri dan foto pasangan sebagai fokus utama.",
    background: "#E8C8C8",
    accent: "#9B5265",
    layout: "left",
    images: {
      couple: "/images/templates/other.jpg",
    },
    content: {
      groom: {
        nickname: "Rafael",
        fullName: "Rafael Mahendra, S.T.",
        parents: "Bapak Dimas Mahendra & Ibu Larasati",
      },
      bride: {
        nickname: "Sofia",
        fullName: "Sofia Anindya, S.Psi.",
        parents: "Bapak Hendra Gunawan & Ibu Maya Sari",
      },
      weddingDate: {
        day: "Sabtu",
        date: "12 Desember 2026",
        time: "09.00 - 11.00 WIB",
      },
      ceremony: {
        title: "Pemberkatan Pernikahan",
        time: "09.00 - 11.00 WIB",
        venue: "Gereja Katedral Bandung",
        address: "Jl. Merdeka No. 14, Bandung",
        mapsUrl: "https://maps.google.com/?q=Gereja+Katedral+Bandung",
      },
      reception: {
        title: "Wedding Reception",
        time: "18.00 - 21.00 WIB",
        venue: "The Trans Luxury Hotel",
        address: "Jl. Gatot Subroto No. 289, Bandung",
      },
      story:
        "Dua perjalanan yang berbeda akhirnya bertemu di waktu yang tepat. Dari persahabatan tumbuh cinta, dan dari cinta lahir keputusan untuk membangun masa depan bersama.",
      quote:
        "Love is not just looking at each other, but looking in the same direction.",
      rsvp: {
        deadline: "5 Desember 2026",
        contactName: "Sofia",
        phone: "0813-4567-8901",
      },
    },
    features: [
      "Responsive Design",
      "Wedding Gallery",
      "Event Information",
      "Digital RSVP",
    ],
  },

  {
    id: "pure-minimalist",
    name: "Pure Minimalist",
    category: "Minimalist",
    price: 79000,
    description:
      "Desain minimalis dengan foto pasangan di sebelah kiri dan undangan di sebelah kanan.",
    background: "#DCE3D5",
    accent: "#61745B",
    layout: "right",
    images: {
      couple: "/images/templates/other.jpg",
    },
    content: {
      groom: {
        nickname: "Nathan",
        fullName: "Nathan Alvaro, S.T.",
        parents: "Bapak Arman Wijaya & Ibu Dewi Anggraini",
      },
      bride: {
        nickname: "Olivia",
        fullName: "Olivia Celine, S.Ak.",
        parents: "Bapak Robert Santoso & Ibu Anita Putri",
      },
      weddingDate: {
        day: "Sabtu",
        date: "5 Desember 2026",
        time: "10.00 - 12.00 WIB",
      },
      ceremony: {
        title: "Akad Nikah",
        time: "10.00 - 12.00 WIB",
        venue: "The Gaia Hotel Bandung",
        address: "Jl. Dr. Setiabudi No. 430, Bandung",
        mapsUrl: "https://maps.google.com/?q=The+Gaia+Hotel+Bandung",
      },
      reception: {
        title: "Resepsi",
        time: "13.00 - 16.00 WIB",
        venue: "The Gaia Hotel Bandung",
        address: "Jl. Dr. Setiabudi No. 430, Bandung",
      },
      story:
        "Kami percaya bahwa kebahagiaan sering hadir dalam hal-hal sederhana. Bersama, kami ingin menciptakan rumah yang penuh cinta, ketenangan, dan rasa syukur.",
      quote:
        "The best thing to hold onto in life is each other.",
      rsvp: {
        deadline: "28 November 2026",
        contactName: "Nathan",
        phone: "0814-5678-9012",
      },
    },
    features: [
      "Responsive Design",
      "Wedding Gallery",
      "Event Information",
      "Digital RSVP",
    ],
  },

  {
    id: "blooming-love",
    name: "Blooming Love",
    category: "Floral",
    price: 95000,
    description:
      "Desain romantis dengan nuansa bunga yang lembut.",
    background: "#F2DCE2",
    accent: "#A45D77",
    layout: "center",
    images: {
      groom: "/images/templates/eternal-groom.jpg",
      bride: "/images/templates/eternal-bride.jpg",
    },
    content: {
      groom: {
        nickname: "Dimas",
        fullName: "Dimas Arya Saputra",
        parents: "Bapak Rudi Saputra & Ibu Fitri Handayani",
      },
      bride: {
        nickname: "Alya",
        fullName: "Alya Safitri Putri",
        parents: "Bapak Fajar Nugraha & Ibu Ratna Dewi",
      },
      weddingDate: {
        day: "Minggu",
        date: "27 Desember 2026",
        time: "08.00 - 10.00 WIB",
      },
      ceremony: {
        title: "Akad Nikah",
        time: "08.00 - 10.00 WIB",
        venue: "Grand Hotel Preanger",
        address: "Jl. Asia Afrika No. 81, Bandung",
        mapsUrl: "https://maps.google.com/?q=Grand+Hotel+Preanger+Bandung",
      },
      reception: {
        title: "Resepsi Pernikahan",
        time: "11.00 - 14.00 WIB",
        venue: "Grand Hotel Preanger",
        address: "Jl. Asia Afrika No. 81, Bandung",
      },
      story:
        "Seperti bunga yang tumbuh dan mekar pada waktunya, kisah kami berkembang melalui setiap pertemuan, doa, dan perjalanan yang kami lalui bersama.",
      quote:
        "Where there is love, there is life.",
      rsvp: {
        deadline: "20 Desember 2026",
        contactName: "Alya",
        phone: "0815-6789-0123",
      },
    },
    features: [
      "Responsive Design",
      "Wedding Gallery",
      "Event Information",
      "Digital RSVP",
    ],
  },
];
