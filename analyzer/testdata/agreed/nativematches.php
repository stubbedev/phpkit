<?php
namespace Agreed\Nativematches;
class R {
 function e(string $s): void { if (preg_match('/a(b)/', $s, $m) === 0) { \Agreed\shown($m); return; } \Agreed\shown($m); }
 function f(string $s): void { if (preg_match('/a(b)/', $s, $m)) { \Agreed\shown($m); return; } \Agreed\shown($m); }
 function h(string $s): void { preg_match_all('/a(b)/', $s, $m); \Agreed\shown($m); }
 function i(string $s): void { preg_match('/a(b)/', $s, $m); \Agreed\shown($m); }
 function k(string $s): void { if (preg_match_all('/a(b)/', $s, $m) > 0) { \Agreed\shown($m); return; } \Agreed\shown($m); }
 function l(string $s): void { if (preg_match_all('/a(b)/', $s, $m) === 0) { \Agreed\shown($m); return; } \Agreed\shown($m); }
}
