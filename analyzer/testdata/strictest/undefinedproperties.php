<?php
namespace Undefinedproperties;
final class F { private int $pr = 1; }
class V { public ?V $v = null; private int $pr = 1; protected int $pt = 1; public static int $st = 1; }
class W extends V { public int $w = 1; }
/** @property int $mp */
class M { private int $pr = 1; public function __get(string $n): mixed { return 1; } }
#[\AllowDynamicProperties]
class Dy {}
class U {
  public function a(F $f, V $v, V|W $vw, W $w, F|V $fv, \stdClass $s, ?F $nf, M $m, ?W $nw, object $o, Dy $d, ?Dy $nd): void {
    echo $f->x ?? 1;
    echo $f->pr ?? 1;
    echo $v->pr ?? 1;
    echo $v->pt ?? 1;
    echo $vw->w ?? 1;
    echo $fv->x ?? 1;
    echo $s->x ?? 1;
    echo $nf?->x ?? 1;
    echo $nf->x ?? 1;
    echo $m->pr ?? 1;
    echo $m->q ?? 1;
    echo $m->mp ?? 1;
    echo $nw?->pt ?? 1;
    echo isset($f->x);
    echo isset($v->pr);
    echo isset($f->pr);
    echo $o->x ?? 1;
    echo $v->v->x ?? 1;
    echo $v->v?->pr ?? 1;
    echo $d->x ?? 1;
    echo $nd?->x ?? 1;
    $n = 'x'; echo $v->$n ?? 1; echo $f->$n ?? 1;
    unset($v->x); unset($f->x);
    $v->x ??= 1;
    $f->x ??= 1;
  }
}
