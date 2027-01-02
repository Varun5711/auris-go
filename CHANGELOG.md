# Changelog

Versions follow [semantic versioning](https://semver.org). Until 1.0.0 a minor version can change names.

## 0.4.0 (2 January 2027)
- `campus.Topic` has `Reading`: what the outline lists to read for a session, as written.

## 0.3.0 (2 January 2027)
- `auris.ReadNextSemester` reads what the student is registered for in the semester to come: sections, class times and exams.

## 0.2.0 (2 January 2027)
- `campus.Deadline` has `Work`: whether Moodle has an assignment, still waits for it, or takes nothing for it. It's empty when Moodle doesn't say.
- It has `Opens` too: when a quiz can be started.

## 0.1.1 (2 January 2027)
Other numbers in two of the tests. The packages are the same.

## 0.1.0 (2 January 2027)
The first version.
- `auris` reads eleven pages of AURIS 2, and `moodle` the calendar and the grade pages.
- `attendance`, `gpa` and `study` do the maths, on values from `campus`.
