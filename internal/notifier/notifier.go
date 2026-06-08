package notifier

type Notifier interface {
	Send(title, message string) error
}
