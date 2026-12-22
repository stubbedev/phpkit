<?php

namespace Checks\CallableArrays;

class G
{
    public function m(): void
    {
    }
    public static function s(): void
    {
    }
    private function p(): void
    {
    }
    private static function ps(): void
    {
    }
    public function run(): void
    {
        $this->p();
        self::ps();
        take([$this, 'p']);
        take([$this, 'nope']);
        take([self::class, 'ps']);
        take([self::class, 'm']);
        take([static::class, 'm']);
        take([static::class, 'nope']);
        take(['self', 'm']);
    }
}
final class FG
{
    public function m(): void
    {
    }
    public static function s(): void
    {
    }
}
class Inv
{
    public function __call(string $n, array $a): mixed
    {
        return 1;
    }
    public function k(): void
    {
    }
}
class SInv
{
    public static function __callStatic(string $n, array $a): mixed
    {
        return 1;
    }
}
abstract class Ab
{
    abstract public static function s(): void;
}
interface If_
{
    public static function s(): void;
    public function m(): void;
}
function take(callable $c): void
{
    $c();
}
/** @template T of G
 * @param class-string<T> $t
 * @param T $to
 * @param T|FG $tu
 */
function tt(string $t, object $to, object $tu): void
{
    take([$t, 'm']);
    take([$t, 's']);
    take([$t, 'nope']);
    take([$to, 'm']);
    take([$to, 'nope']);
    take([$tu, 'm']);
}
/**
 * @param class-string<G> $g
 * @param class-string $any
 * @param non-empty-string $ne
 * @param class-string<FG> $fg
 * @param class-string<Inv> $inv
 * @param G|string $gs
 * @param class-string<SInv> $sinv
 * @param class-string<G>|class-string<FG> $two
 * @param 's'|'m' $sm
 * @param 's'|'nope' $sn
 * @param class-string<Ab> $ab
 * @param class-string<If_> $if
 * @param G&\Countable $gc
 * @param object{a: int} $shape
 * @param class-string<G>|G $cg
 */
function f(string $g, string $any, string $s, string $ne, string $fg, string $inv, object $o, G|string $gs, string $sinv, string $two, string $sm, string $sn, string $ab, string $if, object $gc, object $shape, \Closure $cl, mixed $mx, G|FG $gfg, ?G $ng, FG $fgo, $cg): void
{
    take([$g, 'm']);
    take([$g, 's']);
    take([$g, 'nope']);
    take([$g, 'p']);
    take([$g, 'ps']);
    take([$s, 'm']);
    take([$ne, 'm']);
    take([$any, 'm']);
    take([$fg, 'm']);
    take([$fg, 's']);
    take([$fg, 'nope']);
    take([$inv, 'x']);
    take([$inv, 'k']);
    take([$sinv, 'x']);
    take([$o, 'm']);
    take([$gs, 'm']);
    take([$gs, 'nope']);
    take([$gs, 's']);
    take([$two, 'm']);
    take([$two, 's']);
    take([new G(), $sm]);
    take([new G(), $sn]);
    take([new FG(), $sm]);
    take([new FG(), $sn]);
    take([$g, $sm]);
    take([$g, $sn]);
    take([$ab, 's']);
    take([$if, 's']);
    take([$if, 'm']);
    take([$gc, 'm']);
    take([$gc, 'count']);
    take([$gc, 'nope']);
    take([$shape, 'm']);
    take([$cl, '__invoke']);
    take([$cl, 'nope']);
    take([$cl, 'bindTo']);
    take([$mx, 'm']);
    take([$gfg, 'm']);
    take([$gfg, 'nope']);
    take([$ng, 'm']);
    take([$fgo, 'nope']);
    take([$cg, 'm']);
    take([$cg, 's']);
    take([new Inv(), 'x']);
    take([new Inv(), 'k']);
    take([new SInv(), 'x']);
    take([SInv::class, 'x']);
    take([Inv::class, 'x']);
    take([If_::class, 'm']);
    take([If_::class, 's']);
    take([G::class, 'm']);
    take([G::class, 's']);
    take([G::class, 'nope']);
    take([FG::class, 'm']);
    take([FG::class, 'nope']);
    take(['Unknown', 'm']);
    take([new Unknown(), 'm']);
    take([new G(), 'm']);
    take([new G(), 'nope']);
    take([new G(), 'p']);
    take([new G(), 'ps']);
    take([1, 'm']);
    take(['G', 1]);
    take([null, 'm']);
    take([$s, $s]);
    take([$g, $s]);
    take([G::class, 'M']);
    take([G::class, 'S']);
    take([$g, 'parent::s']);
    take([new G(), 'G::m']);
    array_map([$g, 'm'], [1]);
    usort($o, [$g, 'nope']);
}
