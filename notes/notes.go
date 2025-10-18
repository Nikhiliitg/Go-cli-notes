package notes

import (
    "encoding/json"
    "fmt"
    "os"
)

const noteFile = "notes.json"

// Read all notes
func ReadNotes() []string {
    var notes []string
    if _, err := os.Stat(noteFile); err == nil {
        data, _ := os.ReadFile(noteFile)
        json.Unmarshal(data, &notes)
    }
    return notes
}

// Save notes to file
func SaveNotes(notes []string) {
    data, _ := json.Marshal(notes)
    os.WriteFile(noteFile, data, 0644)
}

// Add a new note
func AddNote(note string) {
    notes := ReadNotes()
    notes = append(notes, note)
    SaveNotes(notes)
}

// Delete a note by index (1-based)
func DeleteNote(index int) error {
    notes := ReadNotes()
    if index < 1 || index > len(notes) {
        return fmt.Errorf("invalid index")
    }
    notes = append(notes[:index-1], notes[index:]...)
    SaveNotes(notes)
    return nil
}

// View a note by index (1-based)
func ViewNote(index int) (string, error) {
    notes := ReadNotes()
    if index < 1 || index > len(notes) {
        return "", fmt.Errorf("invalid index")
    }
    return notes[index-1], nil
}
