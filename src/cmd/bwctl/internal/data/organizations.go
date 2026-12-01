// Package data contains the site's static content — organization registry, events, news, FAQ, and donation entries — together with types and helpers for loading harvested runtime data.
package data

// SocialSites holds the social media profile URLs for an organization.
type SocialSites struct {
	Facebook  string // Facebook page URL; empty if not available
	X         string // X (formerly Twitter) profile URL; empty if not available
	Instagram string // Instagram profile URL; empty if not available
	YouTube   string // YouTube channel URL; empty if not available
}

// Organization represents an advocacy organization to feature on the site.
type Organization struct {
	ID           string      // unique identifier used to reference this org from other data structures
	Name         string      // display name shown on cards and in navigation
	Description  string      // one-sentence summary shown on the organization card
	Website      string      // canonical home page URL; always populated
	Thumbnail    string      // path to logo image relative to dist/; use PlaceholderImage if unknown
	NewsUrl      string      // URL to the org's news or press page; empty if not available
	EventsUrl    string      // URL to the org's events page; empty if not available
	DonateUrl    string      // URL to the org's donation page; empty if not available
	ContactUsUrl string      // URL to the org's contact page; empty if not available
	SocialSites  SocialSites // social media profile URLs
}

// OrgGroup represents a category of organizations.
type OrgGroup struct {
	Type          string         // category label displayed as a section heading on the organizations page
	Organizations []Organization // ordered list of organizations in this category
}

// PlaceholderImage is the fallback thumbnail path used when an org has no logo.
const PlaceholderImage = "images/placeholder.jpg"

// ContributeExample is the canonical Go snippet shown on the contribute page.
// Update this whenever the Organization struct fields change.
const ContributeExample = `{
    ID:          "your-organization",
    Name:        "Your Organization Name",
    Description: "A one-sentence description of your work.",
    Website:     "https://yourwebsite.org",
    Thumbnail:   "images/placeholder.jpg",
    NewsUrl:     "https://yourwebsite.org/news",
    EventsUrl:   "https://yourwebsite.org/events",
    DonateUrl:    "https://yourwebsite.org/donate",
    ContactUsUrl: "https://yourwebsite.org/contact",
    SocialSites: SocialSites{
        Facebook:  "https://facebook.com/yourpage",
        X:         "https://x.com/yourhandle",
        Instagram: "https://instagram.com/yourhandle",
        YouTube:   "https://youtube.com/@yourchannel",
    },
},`

// OrganizationMap provides O(1) lookup of organizations by ID.
// Built at startup from OrgGroups — panics if any ID is missing or duplicated.
var OrganizationMap map[string]*Organization

func init() {
	OrganizationMap = make(map[string]*Organization)
	for i := range OrgGroups {
		for j := range OrgGroups[i].Organizations {
			org := &OrgGroups[i].Organizations[j]
			if org.ID == "" {
				panic("organization " + org.Name + " has no ID")
			}
			if _, exists := OrganizationMap[org.ID]; exists {
				panic("duplicate organization ID: " + org.ID)
			}
			OrganizationMap[org.ID] = org
		}
	}
}

// FindOrgByID returns the organization with the given ID, or nil if not found.
func FindOrgByID(id string) *Organization {
	return OrganizationMap[id]
}

// OrgGroups is the list of organization groups to display on the site.
var OrgGroups = []OrgGroup{
	{
		Type: "Legal",
		Organizations: []Organization{
			{
				ID:           "intactglobal",
				Name:         "Intact Global",
				Description:  "Support our mission to protect all children from forced, non-religious genital cutting.",
				Website:      "https://intactglobal.org",
				Thumbnail:    "images/intactglobal.svg",
				NewsUrl:      "https://intactglobal.org/press",
				EventsUrl:    "",
				DonateUrl:    "https://www.intactglobal.org/support/donate",
				ContactUsUrl: "https://www.intactglobal.org/contact",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/intactglobal",
					X:         "https://x.com/intactglobalinc",
					Instagram: "https://www.instagram.com/intactglobalinc",
					YouTube:   "https://www.youtube.com/@IntactGlobal",
				},
			},
			{
				ID:           "intaction",
				Name:         "Intaction",
				Description:  "Advancing the health, well-being, and bodily autonomy of boys and men.",
				Website:      "https://intaction.org",
				Thumbnail:    "images/intaction.jpg",
				NewsUrl:      "https://intaction.org/circumcision-news-complete-listing/",
				EventsUrl:    "",
				DonateUrl:    "https://www.zeffy.com/en-US/embed/donation-form/donate-to-make-a-difference-3786?modal=true",
				ContactUsUrl: "https://intaction.org/contact-us/",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/intaction.org",
					X:         "https://x.com/intaction1",
					Instagram: "https://www.instagram.com/intaction",
					YouTube:   "https://www.youtube.com/intaction1",
				},
			},
			{
				ID:           "galdef",
				Name:         "Genital Autonomy Legal Defense and Education Fund",
				Description:  "To create a world in which the right of everyone to bodily integrity and the freedom to choose what's done to their genitals is legally protected on an equal basis.",
				Website:      "https://www.galdef.org/",
				Thumbnail:    "images/galdef.svg",
				NewsUrl:      "https://www.galdef.org/news/",
				EventsUrl:    "",
				DonateUrl:    "https://www.galdef.org/donate/",
				ContactUsUrl: "https://www.galdef.org/contact/",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/galdef.org",
					X:         "",
					Instagram: "https://www.instagram.com/galdef_official",
					YouTube:   "https://www.youtube.com/@galdef",
				},
			},
			{
				ID:           "circumcisionlawreform",
				Name:         "Circumcision Law Reform",
				Description:  "Protecting children, youth and parents from the harm of circumcision",
				Website:      "https://circumcisionlawreform.org/",
				Thumbnail:    "images/clr.png",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "",
				ContactUsUrl: "https://circumcisionlawreform.org/contact/",
				SocialSites: SocialSites{
					Facebook:  "",
					X:         "",
					Instagram: "",
					YouTube:   "",
				},
			},
			{
				ID:           "arc",
				Name:         "Attorneys For The Rights of the Child",
				Description:  "Protecting children, youth and parents from the harm of circumcision",
				Website:      "https://www.arclaw.org/",
				Thumbnail:    "images/arc.jpeg",
				NewsUrl:      "https://www.arclaw.org/news",
				EventsUrl:    "https://www.arclaw.org/events",
				DonateUrl:    "https://www.arclaw.org/donate",
				ContactUsUrl: "https://www.arclaw.org/contact",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/ARCLAW",
					X:         "https://x.com/arclaw",
					Instagram: "",
					YouTube:   "",
				},
			},
		},
	},
	{
		Type: "Medical",
		Organizations: []Organization{
			{
				ID:           "doc",
				Name:         "Doctors Opposing Circumcision",
				Description:  "An international network of physicians dedicated to protecting the genital integrity and eventual autonomy of all children",
				Website:      "https://www.doctorsopposingcircumcision.org/",
				Thumbnail:    "images/doc.svg",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "",
				ContactUsUrl: "https://www.doctorsopposingcircumcision.org/contact/",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/DoctorsOpposingCircumcision",
					X:         "https://x.com/DocOppCirc",
					Instagram: "",
					YouTube:   "https://www.youtube.com/@doctorsopposingcircumcisio116",
				},
			},
			{
				ID:           "foregen",
				Name:         "Foregen",
				Description:  "Advancing tissue engineering for circumcised men to reclaim their complete body",
				Website:      "https://foregen.org",
				Thumbnail:    "images/foregen.svg",
				NewsUrl:      "https://foregen.org/updates",
				EventsUrl:    "",
				DonateUrl:    "https://foregen.org/donate",
				ContactUsUrl: "",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/foregen",
					X:         "https://x.com/foregen",
					Instagram: "",
					YouTube:   "https://www.youtube.com/@Foregen",
				},
			},
		},
	},
	{
		Type: "Informational",
		Organizations: []Organization{
			{
				ID:           "thecasetowait",
				Name:         "The Case to Wait",
				Description:  "There’s a strong case to wait — he’d statistically choose to keep the foreskin as it's both beneficial and functional.",
				Website:      "https://thecasetowait.org",
				Thumbnail:    "images/thecasetowait.png",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "",
				ContactUsUrl: "https://thecasetowait.org/contact.html",
				SocialSites: SocialSites{
					Facebook:  "",
					X:         "",
					Instagram: "",
					YouTube:   "",
				},
			},
			{
				ID:           "nocircmichigan",
				Name:         "NOCIRC of Michigan",
				Description:  "Preventing Circumcision in Michigan",
				Website:      "https://nocircofmi.org/",
				Thumbnail:    "images/nocirc-michigan.webp",
				NewsUrl:      "",
				EventsUrl:    "https://nocircofmi.org/events/",
				DonateUrl:    "https://nocircofmi.org/donate/",
				ContactUsUrl: "https://nocircofmi.org/contact/",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/NOCIRCofMI/",
					X:         "https://x.com/NOCIRCofMI",
					Instagram: "",
					YouTube:   "",
				},
			},
			{
				ID:           "intactamerica",
				Name:         "Intact America",
				Description:  "Changing the Way America thinks about circumcision",
				Website:      "https://intactamerica.org",
				Thumbnail:    "images/intactamerica.png",
				NewsUrl:      "",
				EventsUrl:    "https://intactamerica.org/events",
				DonateUrl:    "https://intactamerica.org/donate/",
				ContactUsUrl: "",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/intactamerica",
					X:         "https://x.com/intactamerica",
					Instagram: "https://www.instagram.com/intactamerica",
					YouTube:   "https://www.youtube.com/intactamerica",
				},
			},
			{
				ID:           "yourwholebaby",
				Name:         "Your Whole Baby",
				Description:  "The trusted resource for information on circumcision and the foreskin",
				Website:      "https://yourwholebaby.org",
				Thumbnail:    "images/ywb.webp",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "https://www.yourwholebaby.org/donate",
				ContactUsUrl: "https://www.yourwholebaby.org/contact",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/yourwholebaby",
					X:         "https://x.com/YourWholeBaby",
					Instagram: "",
					YouTube:   "",
				},
			},
			{
				ID:           "intacivistcircle",
				Name:         "Intactivist Circle",
				Description:  "Circumcision Ends with Us",
				Website:      "https://intactivist.org",
				Thumbnail:    "images/intactivist-circle.webp",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "",
				ContactUsUrl: "https://intactivist.org/contact/",
				SocialSites: SocialSites{
					Facebook:  "",
					X:         "",
					Instagram: "",
					YouTube:   "",
				},
			},
			{
				ID:           "hegemonmedia",
				Name:         "Hegemon Media",
				Description:  "Brendon Marotta is a filmmaker, author, and journalist.",
				Website:      "https://www.hegemonmedia.com/",
				Thumbnail:    "images/hegemonmedia.png",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "",
				ContactUsUrl: "",
				SocialSites: SocialSites{
					Facebook:  "",
					X:         "",
					Instagram: "",
					YouTube:   "https://www.youtube.com/@bdmarotta",
				},
			},
			{
				ID:           "littleimages",
				Name:         "Little Images",
				Description:  "And God saw everything that he had made, and, behold, it was very good.",
				Website:      "https://littleimages.org/",
				Thumbnail:    "images/little-images.png",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "",
				ContactUsUrl: "https://littleimages.org/contact/",
				SocialSites: SocialSites{
					Facebook:  "",
					X:         "",
					Instagram: "",
					YouTube:   "",
				},
			},
		},
	},
	{
		Type: "Public Outreach",
		Organizations: []Organization{
			{
				ID:           "giaw",
				Name:         "Genital Integrity Awareness Week",
				Description:  "To raise public awareness of the basic human right to genital autonomy of all individuals, regardless of sex.",
				Website:      "https://giaw.org",
				Thumbnail:    "images/giaw.webp",
				NewsUrl:      "",
				EventsUrl:    "https://giaw.org",
				DonateUrl:    "https://www.paypal.com/donate/?cmd=_s-xclick&hosted_button_id=G6VLETWSGSR22&ssrt=1790887007235",
				ContactUsUrl: "",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/GenitalIntegrityAwarenessWeek",
					X:         "",
					Instagram: "",
					YouTube:   "",
				},
			},
			{
				ID:           "savingsoursons",
				Name:         "Saving Our Sons",
				Description:  "An educational grassroots effort providing research based materials on intact health and circumcision.",
				Website:      "https://savingsons.org",
				Thumbnail:    "images/savingoursons.jpg",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "https://www.paypal.com/donate/?cmd=_s-xclick&hosted_button_id=G6VLETWSGSR22&ssrt=1790887007235",
				ContactUsUrl: "http://www.savingsons.org/p/contact.html",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/SavingOurSons/",
					X:         "https://x.com/SavingSons",
					Instagram: "https://www.instagram.com/SavingOurSons",
					YouTube:   "",
				},
			},
			{
				ID:           "bloodstainedmen",
				Name:         "Blood Stained Men",
				Description:  "To warn the American people that circumcision is cruel, worthless, and destructive",
				Website:      "https://bloodstainedmen.com",
				Thumbnail:    "images/bsm.png",
				NewsUrl:      "",
				EventsUrl:    "https://www.bloodstainedmen.com/about-us/events/",
				DonateUrl:    "https://www.bloodstainedmen.com/donate/",
				ContactUsUrl: "https://www.bloodstainedmen.com/contact/",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/BloodstainedMenTheirFriends",
					X:         "https://x.com/BloodstainedMen",
					Instagram: "https://www.instagram.com/bloodstainedmen/",
					YouTube:   "https://www.youtube.com/@BloodstainedMen",
				},
			},
			{
				ID:           "cockfight",
				Name:         "CockFight",
				Description:  "We empower the next generation of parents to safeguard the next generation of boys from circumcision.",
				Website:      "https://cockfight.org",
				Thumbnail:    "images/cock-fight.jpg",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "https://www.paypal.com/donate?token=1a0K98qZvMRP1fmmVgNzszVvMPbI40mfxCasBd8HXcJ_9jJGTdk-iKkYeUA-zf6lMASdKAdMHJyQhe0e",
				ContactUsUrl: "",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/cockfightusa",
					X:         "https://x.com/cockfightusa",
					Instagram: "https://www.instagram.com/cockfightusa",
					YouTube:   "https://www.youtube.com/channel/UCcsSGilKxXTch8Br-vph1yg",
				},
			},
		},
	},
	{
		Type: "Healing",
		Organizations: []Organization{
			{
				ID:           "jennamcclelland",
				Name:         "Jenna McClelland",
				Description:  "Spiritual Healer and Circumcision Researcher",
				Website:      "https://www.alchemizewithjenna.com",
				Thumbnail:    "images/jennamcclelland.jpg",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "",
				ContactUsUrl: "",
				SocialSites: SocialSites{
					Facebook:  "https://www.facebook.com/share/1CLQB8GgvJ/?mibextid=wwXIfr",
					X:         "",
					Instagram: "https://www.instagram.com/jenna_mcclelland_/",
					YouTube:   "https://www.youtube.com/@jenna_mcclelland",
				},
			},
			{
				ID:           "gac",
				Name:         "Genital Autonomy Collective",
				Description:  "Spaces for people seeking support for (violated) genital autonomy who support intersectional ideals.",
				Website:      "https://autonomycollective.org/",
				Thumbnail:    "images/gac.jpeg",
				NewsUrl:      "",
				EventsUrl:    "",
				DonateUrl:    "",
				ContactUsUrl: "",
				SocialSites: SocialSites{
					Facebook:  "",
					X:         "",
					Instagram: "",
					YouTube:   "",
				},
			},
		},
	},
}
