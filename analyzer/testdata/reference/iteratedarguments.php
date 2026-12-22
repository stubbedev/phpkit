<?php
namespace Iteratedarguments;
use function PHPStan\dumpType;
function a(array $l, $un, mixed $mx, string $s): void {
  foreach ($l as $use) { $t = class_exists($use, false) ? 'class' : (interface_exists($use, false) ? 'interface' : 'trait'); }
  $t = class_exists($un, false) ? 'class' : (interface_exists($un, false) ? 'interface' : 'trait');
  $t = class_exists($mx, false) ? 'class' : (interface_exists($mx, false) ? 'interface' : 'trait');
  $t = class_exists($s, false) ? 'class' : (interface_exists($s, false) ? 'interface' : 'trait');
  if (class_exists($l['a'])) { echo 1; } elseif (interface_exists($l['a'])) { echo 2; } elseif (enum_exists($l['a'])) { echo 3; }
}
function b(string $s, mixed $m): void {
  if (interface_exists($s)) { if (class_exists($s)) { echo 1; } }
  if (class_exists($m)) { dumpType($m); if (interface_exists($m)) { echo 1; } } else { dumpType($m); }
}
