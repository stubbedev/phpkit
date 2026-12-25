<?php
namespace Agreed\Uncertainnames;
/** @final */ class Marked { public int $t = 1; public function drop(): void { unset($this->t); } }
final class Real { public int $t = 1; public function drop(): void { unset($this->t); } }
class Open { public int $t = 1; }
function drops(Marked $m, Open $o): void { unset($m->t); unset($o->t); }
function centered(string $s): int { $k = ['h' => false, 'v' => false]; $names = ['t' => 'h', 'u' => 'v'];
 foreach (explode(' ', $s) as $b) { if (isset($names[$b])) { $k[$names[$b]] = $b; } }
 return $k['h'] ? 1 : 2; }
function either(string $s): int { $k = []; $k['h'] = false; $k['v'] = false; $k['w'] = false; foreach (explode(' ', $s) as $b) { $k[rand() ? 'h' : 'v'] = $b; } if ($k['w']) { return 3; } return $k['h'] ? 1 : 2; }
/** @param 'missing'|class-string<Open> $class */
function made(string $class): object { return new $class; }
function known(bool $b): object { $class = $b ? 'missing' : Open::class; return new $class; }
