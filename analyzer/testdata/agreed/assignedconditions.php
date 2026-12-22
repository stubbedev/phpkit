<?php
namespace Agreed\Assignedconditions;
class V {
  /** @param array<string,mixed> $cfg */
  function a(array $cfg, ?string $h, string $l, array $z): void {
    if (!is_array($fs = spl_autoload_functions())) { return; }
    if (is_array($gs = spl_autoload_functions())) { echo 1; }
    if (!is_string($h ??= $l)) { return; }
    if (is_string($i = $l)) { echo $i; }
    if (!is_string($i = $l)) { echo $i; }
    if (!is_int($i = $l)) { echo $i; }
    if (is_int($i = $l)) { echo $i; }
    if (is_int($i = $l) && $z) { echo $i; }
    if (!is_int($i = $l) && $z) { echo $i; }
    $b = !is_int($i = $l);
    $c = is_string($i = $l);
    if (!($i = 5)) { echo 1; }
    if (($i = 5) === 5) { echo 1; }
    if (!(($i = 5) === 5)) { echo 1; }
    if (!(is_string($i = $l) && $z)) { echo 1; }
    if (!method_exists($o = $this, 'a')) { echo 1; }
    if (!$z && !is_string($i = $l)) { echo 1; }
  }
}
