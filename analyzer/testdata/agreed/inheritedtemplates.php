<?php
namespace Agreed\Inheritedtemplates;
interface C {
    /** @template M
     * @param M $e
     * @return (M is int ? string : false) */
    public function indexOf(mixed $e): string|false;
    /** @template N
     * @param N $e */
    public function other(mixed $e): void;
}
abstract class L implements C {
    /** @template M */
    public function indexOf(mixed $e): string|false { return false; }
    /** @template Z */
    public function other(mixed $e): void { }
    /** @template Q */
    public function none(mixed $e): void { }
}
