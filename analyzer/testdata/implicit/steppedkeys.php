<?php
namespace SteppedKeys;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class Rows {
  /** @var array<int, array<string, int>> */
  public array $m = [];
  /** @param array<int, array{a: int, b: string}> $rows */
  public function steps(array $rows, int $j): void {
    $n = 1;
    $this->m[$n++ + -$j]['a'] = 1;
    show($n);
    unset($rows[$n++ + -$j]['b']);
    show($n);
  }
}
/** @param array<int, array{a: int, b: string}> $rows @param array{a: int} $row */
function chained(array $rows, array $row): void {
  $n = 1;
  unset($rows[$n++]['b'], $row[$n++]);
  show($n);
}
