<?php
namespace Loopedrows;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class T {
/** @return array */
private function copyRow(array $rows, int $line): array { return $rows[$line]; }
/** @param array<int, string> $lines */
function a(array $rows, array $lines): void {
    $unmergedRows = [];
    for ($rowKey = 0; $rowKey < \count($rows); ++$rowKey) {
        foreach ($rows[$rowKey] as $column => $cell) {
            foreach ($lines as $lineKey => $line) {
                if (0 === $lineKey) {
                    $rows[$rowKey][$column] = $line;
                } else {
                    if (!\array_key_exists($rowKey, $unmergedRows) || !\array_key_exists($lineKey, $unmergedRows[$rowKey])) {
                        show($unmergedRows);
                        $unmergedRows[$rowKey][$lineKey] = $this->copyRow($rows, $rowKey);
                        show($unmergedRows);
                    }
                    show($unmergedRows);
                    $unmergedRows[$rowKey][$lineKey][$column] = $line;
                    show($unmergedRows);
                }
            }
        }
    }
    show($unmergedRows);
}
function b(int $k, int $l): void {
    $u = [];
}
}
