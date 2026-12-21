<?php
namespace App\ThrowsVoid;
class Failure extends \Exception {}
class Other extends \Exception {}
/** @throws void */
function direct(): void { throw new Failure(); }
/** @throws Failure|Other */
function tagged(): void { throw new Failure(); }
/** @throws void */
function viaTag(): void { tagged(); }
/** @throws void */
function caught(): void { try { throw new Failure(); } catch (Failure $e) {} }
/** @throws void */
function partlyCaught(): void { try { tagged(); } catch (Failure $e) {} }
function untagged(): void {}
/** @throws void */
function implicit(): void { untagged(); }
/** @throws void */
function division(int $x): int { return intdiv(1, $x) + 1 % $x; }
/** @throws void */
function unmatched(int $x): int { return match ($x) { 1 => 1 }; }
/** @throws void */
function inClosure(): void { $f = function (): void { throw new Failure(); }; }
interface Contract { /** @throws void */ public function run(): void; }
class Inherits implements Contract { public function run(): void { throw new Other(); } }
class Overrides implements Contract { /** @throws Other */ public function run(): void { throw new Other(); } }
class Ctor { /** @throws void */ public function __construct() { throw new Failure(); } }
/** @throws void */
function constructs(): void { new Ctor(); }
/**
 * @throws void
 * @throws Failure
 */
function voidAndMore(): void { throw new Failure(); }
final class Hooked
{
    public int $read { /** @throws void */ get => throw new Failure(); }
    public int $written { /** @throws void */ set { if ($value < 0) { throw new Other(); } $this->written = $value; } }
    public int $called { /** @throws void */ get => self::fails(); }
    public int $listed {
        /**
         * @throws void
         * @throws Failure
         */
        get => throw new Failure();
    }
    public int $untagged { get => throw new Failure(); }
    /** @throws Failure */
    private static function fails(): int { throw new Failure(); }
}
/** @throws void|Failure */
function voidUnion(): void {}
/** @throws void */
function callsVoidUnion(): void { voidUnion(); }
