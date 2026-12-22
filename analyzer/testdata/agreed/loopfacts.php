<?php
namespace Agreed\Loopfacts;
abstract class V {
  /** @param array<string, string> $st */
  function k3(array $st, string $p): void { $defs = []; foreach ($st as $k => $v) { $id = $p . $k; $defs[] = $v; } 
    \Agreed\shown($defs);
    foreach ($defs as $d) { \Agreed\shown($defs); echo $id; } 
    if ($defs) { \Agreed\shown($defs); echo $id; } 
    if ($defs !== []) { \Agreed\shown($defs); echo $id; } 
    if (count($defs) > 0) { \Agreed\shown($defs); echo $id; } }
  /** @param array<string, string> $st */
  function k4(array $st, string $p): void { $defs = []; foreach ($st as $k => $v) { $id = $p . $k; $defs[] = $v; } if (count($defs) === 0) { return; } 
    \Agreed\shown($defs);
    echo $id; }
  /** @param array<string, string> $st */
  function k5(array $st, string $p, bool $c): void { $defs = []; if ($c) { $id = $p; $defs[] = $p; } if (count($defs) === 0) { return; } 
    \Agreed\shown($defs);
    echo $id; }
}
