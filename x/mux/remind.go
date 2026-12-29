package mux

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

// Channel for posting reminders -- inits in main
var RemChan chan Reminder

// Stores a reminder to be posted to a given user
type Reminder struct {
	NotifyAfter	time.Time
	Reason		string
	User			discordgo.User
	ChannelID	string
}

// Reminder daemon process that gets started in main and listens on RemChan
func Reminders() {
	// TODO -- Should be a heap and more robust (fix config first)

	// Handle reminders
	for {
		select {
		case r := <- RemChan:
			// Handle new reminder
			Config.Reminders = append(Config.Reminders, r)
			//write()
			
		default:
			// Check for any due reminders
			for i, r := range Config.Reminders {
				if time.Now().After(r.NotifyAfter) {
					// If we have passed the time of desired notification
					Session.ChannelMessageSend(r.ChannelID, r.User.Mention() + " -- " + r.Reason)
					
					// Delete the reminder
					// God this is ugly
					switch len(Config.Reminders) {
					case 1:
						// Make empty safely
						Config.Reminders = []Reminder{}
					case 2:
						// Binary switch
						switch i {
						case 0:
							Config.Reminders = []Reminder{Config.Reminders[1]}
						case 1:
							Config.Reminders = []Reminder{Config.Reminders[0]}
						}
					default:
						i = min(i, len(Config.Reminders) - 1)
						switch i {
						case len(Config.Reminders) - 1:
							// Last
							Config.Reminders = Config.Reminders[:i]
						case 0:
							// First
							Config.Reminders = Config.Reminders[i+1:]
						default:
							// Not first nor last
							Config.Reminders = append(Config.Reminders[:i], Config.Reminders[i+1:]...)
						}
					}

					//write()
				}
			}
		
			time.Sleep(50 * time.Millisecond)
		}
	}
}

// parsePeriod reads one field so a description starting with a number stays intact.
func parsePeriod(s string) (time.Duration, bool) {
	s = strings.TrimPrefix(s, "+")
	var total time.Duration
	for len(s) > 0 {
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		n, err := strconv.ParseInt(s[:i], 10, 64)
		if err != nil {
			return 0, false
		}
		j := i
		for j < len(s) && s[j] >= 'a' && s[j] <= 'z' {
			j++
		}
		var unit time.Duration
		switch s[i:j] {
		case "s", "second", "seconds":
			unit = time.Second
		case "m", "minute", "minutes":
			unit = time.Minute
		case "h", "hour", "hours":
			unit = time.Hour
		case "d", "day", "days":
			unit = 24 * time.Hour
		default:
			return 0, false
		}
		if n > int64((math.MaxInt64-total)/unit) {
			return 0, false
		}
		total += time.Duration(n) * unit
		s = s[j:]
	}
	return total, total > 0
}

func (m *Mux) RemindMe(ds *discordgo.Session, dm *discordgo.Message, ctx *Context) {
	var resp string
	if len(ctx.Fields) < 3 {
		resp = "Please include a time and a description, e.g. remindme 20m take a break."
	} else if dur, ok := parsePeriod(ctx.Fields[1]); !ok {
		resp = "Use a positive time in whole days, hours, minutes or seconds without spaces, e.g. remindme 1h20m take a break."
	} else {
		RemChan <- Reminder{
			NotifyAfter: time.Now().Add(dur),
			Reason:      strings.Join(ctx.Fields[2:], " ") + " ",
			User:        *dm.Author,
			ChannelID:   dm.ChannelID,
		}
		resp = "Reminder set for " + ctx.Fields[1] + " from now."
	}
	resp += "\n"
	ds.ChannelMessageSend(dm.ChannelID, resp)
}
