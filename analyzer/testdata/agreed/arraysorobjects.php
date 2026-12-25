<?php
namespace Agreed\Arraysorobjects;
class P { public int $x = 1; public function m(): int { return 1; } }
/** @param array<string, mixed>|object $c */ function a1($c): void { echo $c->scan; $c->foo(); $c->w = 1; }
/** @param array<string, mixed>|P $c */ function a2($c): void { echo $c->x; echo $c->m(); }
/** @param string|object $c */ function a3($c): void { echo $c->x; echo $c->m(); }
/** @param class-string|object $c */ function a4($c): void { echo $c->x; echo $c->m(); }
/** @param int|P $c */ function a5($c): void { echo $c->x; echo $c->m(); }
function a6(array|object $c): void { echo $c->x; echo $c->m(); }
function a7(string|object $c): void { echo $c->x; echo $c->m(); }
/** @param object|null $c */ function a8($c): void { echo $c->x; echo $c->m(); }
/** @param array|object $c */ function a9($c): void { echo $c->x; echo $c->m(); }
/** @param object|bool $c */ function a10($c): void { echo $c->x; echo $c->m(); }
/** @param mixed $c */ function a11($c): void { if (is_array($c) || is_object($c)) { echo $c->x; echo $c->m(); } }
/** @param scalar|object $c */ function a12($c): void { echo $c->x; echo $c->m(); }
/** @param class-string<P>|P $c */ function a13($c): void { echo $c->x; echo $c->m(); }
/** @param array|object $c */ function b1($c): void { echo $c->x ?? 1; if (isset($c->y)) { echo $c->y; } if (method_exists($c, 'm')) { echo $c->m(); } if (property_exists($c, 'z')) { echo $c->z; } if (is_array($c)) { return; } echo $c->k; }
/** @param array|object|P $c */ function b2($c): void { echo $c->x; }
function b3(string $s): void { $o = json_decode($s); echo $o->x; $v = unserialize($s); echo $v->m(); }
/** @param array|object $c */ function b4($c): void { $c->n[] = 1; $c->v->w = 1; empty($c->e); }
/** @param array|(object{x: int}) $c */ function b5($c): void { echo $c->x; echo $c->y; }
function a($h): void { if (method_exists($h, 'handle')) { $h->handle(); } }
function b($h, $c): void { $m = method_exists($h, 'handle') ? 'handle' : '__invoke'; $h->{$m}($c); $h->$m($c); }
/** @param object|string $h */
function c($h, $c): void { $m = method_exists($h, 'handle') ? 'handle' : '__invoke'; $h->{$m}($c); if (method_exists($h, 'zip')) { $h->zip(); $h->zap(); } if (is_callable([$h, 'zup'])) { $h->zup(); } }
function d($h): void { if (is_string($h) || is_object($h)) { $h->zip(); } if (is_object($h) || class_exists($h)) { $h->zip(); } }
