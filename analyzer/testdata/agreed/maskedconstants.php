<?php
namespace Agreed\Maskedconstants;
class A {
    public const M_A = 1;
    public const M_B = 'x';
    public const F_A = 4;
    public const F_B = 8 * 2;
    public const F_C = \PHP_INT_SIZE;
    public const F_D = \PHP_OS === 'Linux' ? 1 : 2;
    public const Z = 'y';
    public const N = null;
    public const R = 1.5;
    /** @var int-mask-of<self::M_*>|null */
    public $p = 1;
    /** @var int-mask<1, 'x'> */
    public $q = 1;
    /** @var int-mask-of<self::F_*> */
    public $r = 1;
    /**
     * @param int-mask<self::F_A, self::Z> $a
     * @param int-mask-of<self::Z> $b
     * @param int-mask-of<self::F_*>|null $d
     * @param int-mask-of<value-of<array{1, 2}>> $e
     * @param list<int-mask-of<self::M_*>> $f
     * @param int-mask-of<self::N> $n
     * @param int-mask-of<self::R> $o
     * @param int-mask<self::F_A, self::F_B> $ok
     * @return int-mask-of<self::M_*>
     */
    public function f($a, $b, $d, $e, $f, $n, $o, $ok) { return 1; }
}
/**
 * @param int-mask-of<A::M_*> $m
 * @param int-mask-of<A::F_*> $o
 * @return int-mask<A::Z>
 */
function g($m, $o) { return 1; }
