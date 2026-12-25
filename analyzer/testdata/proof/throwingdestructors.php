<?php
namespace ThrowingDestructors;
final class Destructs
{
    /** @throws \RuntimeException */
    public function __destruct() { throw new \RuntimeException('x'); }
}
final class DestructsError
{
    public function __destruct() { throw new \ValueError('x'); }
}
final class DestructsDivides
{
    public function __construct(private int $n) {}
    /** @throws \DivisionByZeroError */
    public function __destruct() { echo intdiv(1, $this->n); }
}
class Base
{
    public function __destruct() { $this->close(); }
    /** @throws \LogicException */
    protected function close(): void { throw new \LogicException('x'); }
}
final class Child extends Base {}
final class Guarded
{
    public function __destruct() { try { throw new \RuntimeException('x'); } catch (\RuntimeException) { echo 'a'; } }
}
function destructs(): void { $o = new Destructs(); echo 'a'; }
function destructsError(): void { $o = new DestructsError(); echo 'a'; }
function destructsDivides(): void { $o = new DestructsDivides(0); echo 'a'; }
function dropped(Destructs $o): void { unset($o); }
function child(): void { new Child(); }
function guarded(): void { $o = new Guarded(); echo 'a'; }
