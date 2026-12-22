<?php
namespace Filteredcallbacks;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class U {
  /** @param array<string, U> $c
   * @param array<array{id: string, commands: mixed}> $ns */
  public function d($m, array $c, array $ns, array $a, mixed $e): void {
    foreach ($a as $n) { if (isset($c[$n])) {} }
    foreach ($a as $n) { foreach ($n['c'] as $l) if (!isset($c[$l])) { $c[$l] = $this; } }
    foreach ($a as $n) { $n['c'] = array_filter($n['c'], static fn ($n) => isset($c[$n])); }
  }
}
