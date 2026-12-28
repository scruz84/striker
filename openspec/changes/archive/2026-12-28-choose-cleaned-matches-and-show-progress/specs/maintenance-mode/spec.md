# Spec Delta

## ADDED Requirements

### Requirement: Progress of a compaction
While a compaction runs, the admin web SHALL show the percentage done, updated at least every 5 seconds. Each table counts by its size and moves the percentage while it is being compacted, not only when it finishes. The percentage MUST NOT go down. Until the tables to compact are known it says that it is getting ready.

#### Scenario: One large table
- **WHEN** a table holding 80% of the data to compact is half copied and nothing else is done
- **THEN** the percentage shows about 36%, since copying counts as 90% of a table's work

#### Scenario: Finished
- **WHEN** the compaction finishes
- **THEN** it shows the size before and after
