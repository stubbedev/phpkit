<?php
namespace Agreed\Negatedchecks;
class V {
  public ?string $p = null;
  function f(string $x): bool { return true; }
  /** @param array<string,mixed> $cfg */
  function a(array $cfg, string $l, bool $c): void {
    if (!is_int($a = $l)) { echo 1; }
    if ($c) { $b = 1; }
    if (!is_string($b = $l)) { echo 1; }

    if (!is_string($cfg['x'] = $l)) { echo 1; }
    if (!in_array($d = 5, [5], true)) { echo 1; }
    if (!method_exists($e = $this, 'a')) { echo 1; }
    if (!is_a($g = $this, V::class)) { echo 1; }
    if (!is_string(trim($h = $l))) { echo 1; }
    if (!is_string(($i = $l))) { echo 1; }
    if (!($j = $this) instanceof V) { echo 1; }
    if (!is_string($k = $l) || $c) { echo 1; }
    $m = !is_string($n = $l);
  }
}
