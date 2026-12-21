<?php
namespace Checks\Instanceof;
enum En: string { case A = 'a'; }
class S { public function __toString(): string { return ''; } }
/**
 * @template T of object
 * @template U
 * @template V of int|string
 * @param T $t
 * @param U $u
 * @param V $v
 * @param class-string $cs
 * @param mixed $em
 * @param array-key $ak
 * @param S|int $si
 * @param object|string $os
 * @param callable-string $cbs
 * @param array{a: int, b: string} $sh
 */
function f($t, $u, $v, string $cs, $em, $im, int $i, ?string $ns, $ak, $si, $os, callable $cb, $cbs, En $e, array $sh, ?int $ni, object $o, bool $b, \Closure $c): void {
    keep($o instanceof $t);
    keep($o instanceof $u);
    keep($o instanceof $v);
    keep($o instanceof $cs);
    keep($o instanceof $em);
    keep($o instanceof $im);
    keep($o instanceof $i);
    keep($o instanceof $ns);
    keep($o instanceof $ak);
    keep($o instanceof $si);
    keep($o instanceof $os);
    keep($o instanceof $cb);
    keep($o instanceof $cbs);
    keep($o instanceof $e);
    keep($o instanceof $sh['a']);
    keep($o instanceof $sh['b']);
    keep($o instanceof $ni);
    keep($o instanceof $b);
    keep($o instanceof $c);
    keep($o instanceof $sh);
    keep($o instanceof $undef);
    keep($o instanceof $o);
    keep($o instanceof ('a' . 'b'));
}
function keep(bool $held): void { echo $held; }
