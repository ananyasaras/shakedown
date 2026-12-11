# Experiments

Signature matches / runs. Meaning and limits: [results](../docs/results.md); predictions written beforehand: [study plans](../docs/study-plans.md).
`pilot`, `example` and `positive-control` directories are checks of the tool, not findings.

Each directory has `config.json`, `results.jsonl` (one line per run), `logs.tar.gz` and checksums.
Re-read one with `shakedown report DIR`; verify with `sha256sum -c SHA256SUMS`.

In a comparison of two builds (marked), the two columns are before and after.

| directory | test | unstressed | stressed | complete |
|---|---|---|---|---|
| [compare/natssrv-hogs8](compare/natssrv-hogs8/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` (comparison) | 19/100 | 0/100 | yes |
| [compare/natssrv-q10](compare/natssrv-q10/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` (comparison) | 14/100 | 0/100 | yes |
| [contention-delinoio-hogs32](contention-delinoio-hogs32/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/50 | 1/50 | yes |
| [contention-delinoio-hogs8](contention-delinoio-hogs8/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/50 | 0/50 | yes |
| [controls/natsgo-hogs8-fixed](controls/natsgo-hogs8-fixed/) | `TestKeyValueWithSources` | 0/100 | 0/100 | yes |
| [controls/natsgo-hogs8-original](controls/natsgo-hogs8-original/) | `TestKeyValueWithSources` | 0/100 | 0/100 | yes |
| [controls/natsgo-q10-fixed](controls/natsgo-q10-fixed/) | `TestKeyValueWithSources` | 0/100 | 0/100 | yes |
| [controls/natsgo-q10-original](controls/natsgo-q10-original/) | `TestKeyValueWithSources` | 3/100 | 2/100 | yes |
| [controls/natsgo-q100-fixed](controls/natsgo-q100-fixed/) | `TestKeyValueWithSources` | 0/100 | 0/100 | yes |
| [controls/natsgo-q100-original](controls/natsgo-q100-original/) | `TestKeyValueWithSources` | 2/100 | 2/100 | yes |
| [controls/natssrv-hogs8-fixed](controls/natssrv-hogs8-fixed/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` | 0/100 | 0/100 | yes |
| [controls/natssrv-hogs8-original](controls/natssrv-hogs8-original/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` | 3/100 | 18/100 | yes |
| [controls/natssrv-q10-fixed](controls/natssrv-q10-fixed/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` | 0/100 | 0/100 | yes |
| [controls/natssrv-q10-original](controls/natssrv-q10-original/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` | 2/100 | 11/100 | yes |
| [controls/natssrv-q100-fixed](controls/natssrv-q100-fixed/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` | 0/100 | 0/100 | yes |
| [controls/natssrv-q100-original](controls/natssrv-q100-original/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` | 1/100 | 3/100 | yes |
| [crewship/confirm-0.5](crewship/confirm-0.5/) | `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` | 0/500 | 1/500 | yes |
| [crewship/contention-hogs32](crewship/contention-hogs32/) | `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` | 0/100 | 1/100 | yes |
| [crewship/contention-hogs8](crewship/contention-hogs8/) | `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` | 0/100 | 1/100 | yes |
| [crewship/sweep-p100ms/cpus0.05-period100ms](crewship/sweep-p100ms/cpus0.05-period100ms/) | `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` | 0/20 | 1/20 | yes |
| [crewship/sweep-p100ms/cpus0.1-period100ms](crewship/sweep-p100ms/cpus0.1-period100ms/) | `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` | 0/20 | 0/20 | yes |
| [crewship/sweep-p100ms/cpus0.25-period100ms](crewship/sweep-p100ms/cpus0.25-period100ms/) | `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` | 0/20 | 0/20 | yes |
| [crewship/sweep-p100ms/cpus0.5-period100ms](crewship/sweep-p100ms/cpus0.5-period100ms/) | `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` | 0/20 | 1/20 | yes |
| [crewship/sweep-p10ms/cpus0.1-period10ms](crewship/sweep-p10ms/cpus0.1-period10ms/) | `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` | 0/20 | 0/20 | yes |
| [crewship/sweep-p10ms/cpus0.25-period10ms](crewship/sweep-p10ms/cpus0.25-period10ms/) | `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` | 0/20 | 0/20 | yes |
| [crewship/sweep-p10ms/cpus0.5-period10ms](crewship/sweep-p10ms/cpus0.5-period10ms/) | `TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted` | 0/20 | 0/20 | yes |
| [dose-0.05](dose-0.05/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/50 | 50/50 | yes |
| [dose-0.15](dose-0.15/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/50 | 1/50 | yes |
| [dose-0.25](dose-0.25/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/50 | 0/50 | yes |
| [dose-0.5](dose-0.5/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/50 | 0/50 | yes |
| [example-budget](example-budget/) | `TestFinishesWithinBudget` | 0/5 | 5/5 | yes |
| [full-control-fixed-0.10](full-control-fixed-0.10/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/200 | 0/200 | yes |
| [full-primary-0.10](full-primary-0.10/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/200 | 139/200 | yes |
| [mtgo/confirm-0.10-p10ms](mtgo/confirm-0.10-p10ms/) | `TestReconnectManagerConcurrentStartStop` | 48/200 | 73/200 | yes |
| [mtgo/contention-pilot](mtgo/contention-pilot/) | `TestReconnectManagerConcurrentStartStop` | 5/10 | 2/10 | yes |
| [mtgo/contention-primary](mtgo/contention-primary/) | `TestReconnectManagerConcurrentStartStop` | 60/200 | 67/200 | yes |
| [mtgo/positive-control](mtgo/positive-control/) | `TestReconnectManagerConcurrentStartStop` | 10/10 | 10/10 | yes |
| [mtgo/primary-0.10](mtgo/primary-0.10/) | `TestReconnectManagerConcurrentStartStop` | 55/200 | 64/200 | yes |
| [mtgo/secondary-0.05](mtgo/secondary-0.05/) | `TestReconnectManagerConcurrentStartStop` | 11/50 | 16/50 | yes |
| [mtgo/secondary-0.10-p10ms](mtgo/secondary-0.10-p10ms/) | `TestReconnectManagerConcurrentStartStop` | 12/50 | 26/50 | yes |
| [native-ubuntu/compare/natssrv-hogs8](native-ubuntu/compare/natssrv-hogs8/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` (comparison) | 17/100 | 0/100 | yes |
| [native-ubuntu/compare/natssrv-q10](native-ubuntu/compare/natssrv-q10/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` (comparison) | 18/100 | 0/100 | yes |
| [native-ubuntu/delinoio-0.10](native-ubuntu/delinoio-0.10/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/200 | 34/200 | yes |
| [native-ubuntu/delinoio-fixed-0.10](native-ubuntu/delinoio-fixed-0.10/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/200 | 0/200 | yes |
| [native-ubuntu/pilot-budget-0.05](native-ubuntu/pilot-budget-0.05/) | `TestFinishesWithinBudget` | 0/10 | 10/10 | yes |
| [pilot-0.10](pilot-0.10/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/5 | 1/4 | **no: excluded from findings** |
| [pilot2-0.10](pilot2-0.10/) | `TestTransferWriteResumeAndNextChunkBudget` | 0/10 | 7/10 | yes |
| [sample/grpc-hogs8](sample/grpc-hogs8/) | `Test/AggregatedConnectivityStateAndAutoConnect` | 0/100 | 0/100 | yes |
| [sample/grpc-q10](sample/grpc-q10/) | `Test/AggregatedConnectivityStateAndAutoConnect` | 0/100 | 0/100 | yes |
| [sample/grpc-q100](sample/grpc-q100/) | `Test/AggregatedConnectivityStateAndAutoConnect` | 0/100 | 0/100 | yes |
| [sample/natsgo-hogs8](sample/natsgo-hogs8/) | `TestKeyValueWithSources` | 1/100 | 1/100 | yes |
| [sample/natsgo-q10](sample/natsgo-q10/) | `TestKeyValueWithSources` | 0/100 | 5/100 | yes |
| [sample/natsgo-q100](sample/natsgo-q100/) | `TestKeyValueWithSources` | 0/100 | 2/100 | yes |
| [sample/natssrv-hogs8](sample/natssrv-hogs8/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` | 1/100 | 21/100 | yes |
| [sample/natssrv-q10](sample/natssrv-q10/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` | 0/100 | 13/100 | yes |
| [sample/natssrv-q100](sample/natssrv-q100/) | `TestMQTTRetainedMessageWithDelSubjectIsNotRestored` | 0/100 | 4/100 | yes |
| [sample/quic-hogs8](sample/quic-hogs8/) | `TestRandomNumbers` | 0/100 | 0/100 | yes |
| [sample/quic-q10](sample/quic-q10/) | `TestRandomNumbers` | 0/100 | 0/100 | yes |
| [sample/quic-q100](sample/quic-q100/) | `TestRandomNumbers` | 0/100 | 0/100 | yes |
| [sample/raft-hogs8](sample/raft-hogs8/) | `TestRaft_LeadershipTransferLeaderRejectsClientRequests` | 0/100 | 0/100 | yes |
| [sample/raft-q10](sample/raft-q10/) | `TestRaft_LeadershipTransferLeaderRejectsClientRequests` | 0/100 | 0/100 | yes |
| [sample/raft-q100](sample/raft-q100/) | `TestRaft_LeadershipTransferLeaderRejectsClientRequests` | 0/100 | 0/100 | yes |
