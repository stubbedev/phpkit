<?php
namespace Agreed\Inheritedreturns;
interface Dec {
    /** @param null|object $s
     * @return non-empty-string */
    public function a($s);
    /** @param null|object $s
     * @return non-empty-string */
    public function b($s);
    /** @return non-empty-string */
    public function c(): string;
    /** @param int $s
     * @return non-empty-string */
    public function d($s): string;
}
class A implements Dec {
    /** @param object $s */
    public function a($s) { return ''; }
    /** Text. */
    public function b($s) { return ''; }
    /** @throws \Exception */
    public function c(): string { return ''; }
    /** @param int $s */
    public function d($s): string { return ''; }
}
class Pa { /** @return non-empty-string */ public function a() { return 'a'; } /** @param int $x
 * @return non-empty-list<int> */ public function b($x): array { return [1]; } }
class Ch extends Pa { /** @throws \Exception */ public function a() { return ''; } /** @param int $x */ public function b($x): iterable { return []; } }
function f(A $a, Ch $c): void {
    \Agreed\shown($a->a($a));
    \Agreed\shown($a->b($a));
    \Agreed\shown($a->c());
    \Agreed\shown($a->d(1));
    \Agreed\shown($c->a());
    \Agreed\shown($c->b(1));
}
