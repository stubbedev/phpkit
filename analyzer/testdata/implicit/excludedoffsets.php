<?php
namespace Excludedoffsets;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class Cmd { function n(): string { return 'a'; } }
class U {
  /** @param non-empty-array<Cmd>|null $c
   * @param array<string, Cmd> $d
   * @param array<string, Cmd>|string $e
   * @param array{a: Cmd}|null $f
   * @param array{a?: Cmd, b: int}|null $g */
  public function b(?array $c, mixed $m, array $d, string $s, $e, $f, $g): void {
    if (!$c[$m] instanceof Cmd) { show($c); $c[$m] = 1; }
    if (!$c[$s] instanceof Cmd) { show($c); $c[$s] = 1; }
    if (!$c['a'] instanceof Cmd) { show($c); }
    if (!$d[$s] instanceof Cmd) { show($d); $d[$m] = 1; }
    if (!$d['a'] instanceof Cmd) { show($d); }
    if (!$f['a'] instanceof Cmd) { show($f); }
    if (!$g['a'] instanceof Cmd) { show($g); }
    if (!$g['b'] instanceof Cmd) { show($g); }
    if ($c[$s] === null) { show($c); }
    if ($d[$s] === null) { show($d); }
    if ($d[$s] === 5) { show($d); }
    if ($c[$s] === 5) { show($c); }
  }
}
