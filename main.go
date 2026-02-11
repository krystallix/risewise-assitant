package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/me/risewise-assistant/supabase"
)

func main() {
	_ = godotenv.Load()

	supabase.Init()
	token := os.Getenv("DISCORD_BOT_TOKEN")
	if token == "" {
		log.Fatal("DISCORD_BOT_TOKEN is not set")
	}

	dg, err := discordgo.New(token)
	if err != nil {
		log.Fatal("error creating Discord session: ", err)
	}

	defer dg.Close()

	dg.AddHandler(onMessageCreate)

	err = dg.Open()
	if err != nil {
		log.Fatal("error opening Discord connection: ", err)
	}
	log.Println("Discord bot is online")

	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	log.Fatal(app.Listen(":3000"))
}

func onMessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.Bot {
		return
	}

	content := strings.TrimSpace(m.Content)
	const prefix = "!aki "

	if !strings.HasPrefix(content, prefix) {
		return
	}

	s.ChannelTyping(m.ChannelID)
	query := strings.TrimSpace(strings.TrimPrefix(content, prefix))

	results, err := supabase.SearchProducts(query)
	if err != nil || len(results) == 0 {
		s.ChannelMessageSend(m.ChannelID, "❌ Data aki tidak ditemukan.")
		return
	}

	// Limit hasil maksimal 5-6 pesan agar tidak dianggap spam oleh Discord
	for i, p := range results {
		if i >= 6 {
			break
		}

		// Kirim embed secara individu per produk
		embed := formatSingleProduct(p)
		s.ChannelMessageSendEmbed(m.ChannelID, embed)

		// Opsional: Beri sedikit jeda jika hasil banyak agar urutan tidak berantakan
		// time.Sleep(200 * time.Millisecond)
	}
}

func formatSingleProduct(p supabase.ProductDetail) *discordgo.MessageEmbed {
	var v strings.Builder

	// Menggunakan ANSI untuk styling teks di dalam blok kode
	v.WriteString(fmt.Sprintf("🔋 %s %s", strings.ToUpper(p.Merek), strings.ToUpper(p.Tipe)))
	v.WriteString("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	v.WriteString(fmt.Sprintf("Kapasitas : %s\n", p.Specifications[0].Kapasitas))
	v.WriteString(fmt.Sprintf("Harga Beli : Rp %s\n", formatRupiah(p.HargaJual)))
	v.WriteString(fmt.Sprintf("Harga Tukar Tambah : Rp %s\n", formatRupiah(p.HargaTukar)))
	v.WriteString("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	v.WriteString(fmt.Sprintf("HARGA MODAL : Rp %s\n", formatRupiah(p.HargaModal)))

	if p.HargaTukar < p.HargaModal {
		nombok := p.HargaModal - p.HargaTukar
		v.WriteString("\n[ ALERT ]\n")
		v.WriteString(fmt.Sprintf("-Rp %s", formatRupiah(nombok)))
	} else {
		margin := p.HargaTukar - p.HargaModal
		v.WriteString(fmt.Sprintf("\n[ MARGIN ]\n"))
		v.WriteString(fmt.Sprintf("+Rp %s", formatRupiah(margin)))
	}

	// Bagian Aplikasi Mobil (di luar blok ANSI agar emoji terlihat)
	var appText string
	if len(p.Applications) > 0 {
		var apps []string
		for j := 0; j < len(p.Applications) && j < 5; j++ { // limit 5 mobil
			apps = append(apps, p.Applications[j].NamaMobil)
		}
		appText = "**Aplikasi:** " + strings.Join(apps, ", ")
		if len(p.Applications) > 5 {
			appText += fmt.Sprintf(" _(+%d lainnya)_", len(p.Applications)-5)
		}
	} else {
		appText = "_Data aplikasi tidak tersedia_"
	}

	return &discordgo.MessageEmbed{
		Title:       "AKI MOBIL JOGJA",
		Description: v.String() + "\n" + appText,
		Color:       0xfe019a,
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: *p.Gambar,
		},
	}
}

// Helper function untuk format rupiah
func formatRupiah(amount int64) string {
	str := fmt.Sprintf("%d", amount)
	n := len(str)
	if n <= 3 {
		return str
	}

	var result strings.Builder
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			result.WriteString(".")
		}
		result.WriteByte(str[i])
	}
	return result.String()
}
