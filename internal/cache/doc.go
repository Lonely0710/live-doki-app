// Package cache stores the fetched public announcements in a plain JSON
// file (still no database), so a restart starts with the last sync's data
// instead of an empty calendar. The snapshot keeps announcements, edits,
// refresh times and the public links and validators needed for rechecks.
// Shows, rounds and entries are derived again on load.
//
// The file carries a version. A file written by another version is
// ignored, and a corrupt one is moved aside instead of stopping the app;
// the next successful sync writes a fresh snapshot.
package cache
