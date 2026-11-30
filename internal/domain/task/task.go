package task

// Task represents an incoming task from a queue.
type Task struct {
	Recipient Recipient // email@example.com
	Template  Template  // verify_email|change_email|change_password
	Data      Data      // {"name": "Ivan", "action_url": "..."}
}

// NewTask validates the raw fields and returns a valid [Task] value.
func NewTask(rawRecipient, rawTemplate string, rawData Data, allowedScheme, allowedHost string) (Task, error) {
	recipient, err := NewRecipient(rawRecipient)
	if err != nil {
		return Task{}, err
	}

	template, err := NewTemplate(rawTemplate)
	if err != nil {
		return Task{}, err
	}

	data, err := NewData(rawData, allowedScheme, allowedHost)
	if err != nil {
		return Task{}, err
	}

	return Task{
		Recipient: recipient,
		Template:  template,
		Data:      data,
	}, nil
}
