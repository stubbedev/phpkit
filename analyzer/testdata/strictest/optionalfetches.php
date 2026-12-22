<?php
namespace Optionalfetches;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class M { public function __get(string $n): mixed { return 1; } }
class V { public ?V $v = null; private int $pr = 1; public array $arr = []; }
class U {
  public function a(?V $o, ?object $b, ?M $m, V $n, ?string $s): void {
    echo $o?->x ?? 1;
    echo isset($o?->x);
    echo empty($o?->x);
    echo $o?->x['a'] ?? 1;
    echo $o?->v?->x ?? 1;
    echo $o?->v->x ?? 1;
    echo $n?->x ?? 1;
    echo $b?->x ?? 1;
    echo $m?->x ?? 1;
    echo $o?->pr ?? 1;
    echo isset($o?->v?->x);
    echo isset($o?->v->x['a']);
    echo $s?->x ?? 1;
    echo $n->x ?? 1;
    echo isset($n->x);
    echo $n->pr ?? 1;
    echo $o?->arr['x'] ?? 1;
    echo $o?->foo() ?? 1;
    if ($o?->x) {}
    $o?->x ??= 1;
    unset($o?->x);
    if (property_exists($n, 'q')) { echo $n?->q ?? 1; echo $n->q; }
    if (isset($o?->zz)) { echo $o->zz; }
  }
  public function b(mixed $m, $im, object $o, string $s, U|string $us): void {
    if (method_exists($im, 'handle')) { show($im); $im->handle(); echo $im[0]; strlen($im); foreach ($im as $x) {} }
    if (method_exists($o, 'handle')) { show($o); $o->handle(); }
    if (method_exists($s, 'handle')) { show($s); $s->handle(); $s::handle(); }
    if (method_exists($us, 'handle')) { show($us); $us->handle(); }
    if ($m && method_exists($m, 'handle')) { show($m); $m->handle(); }
    if (is_object($m) && method_exists($m, 'handle')) { show($m); $m->handle(); }
    if (method_exists($m, 'handle') && $m->handle()) { }
    if (!method_exists($m, 'handle')) { show($m); return; }
    if (property_exists($im, 'handle')) { show($im); echo $im->handle; }
    $me = 'handle'; $c = method_exists($im, 'k') ? 'k' : 'z'; $im->$c();
  }
}
