<?php

namespace App\WrittenResults;

function watched(object $door): bool
{
    return $door instanceof Door;
}

abstract class Frame
{
    protected bool $locked = false;

    public function isLocked(): bool
    {
        return $this->locked;
    }
}

trait Handle
{
    private bool $held = true;

    private function isHeld(): bool
    {
        return boolval($this->held);
    }

    private function letGo(int $hands): int
    {
        if ($hands > 1) {
            $this->held = false;
        }

        return $hands;
    }
}

final class Key
{
    public string $name = 'key';
}

final class Door extends Frame
{
    use Handle;

    private bool $open = true;

    private string $field = 'open';

    private int $uses = 0;

    private ?Key $key = null;

    private bool $hooked {
        get => $this->open;
    }

    public function isOpen(): bool
    {
        return $this->open;
    }

    private function isReady(): bool
    {
        return $this->isOpen();
    }

    private function isEvenOpen(int $depth): bool
    {
        return $depth === 0 ? $this->open : $this->isOddOpen($depth - 1);
    }

    private function isOddOpen(int $depth): bool
    {
        return $depth !== 0 && $this->isEvenOpen($depth - 1);
    }

    private function isOpenOrLocked(int $depth): bool
    {
        return $depth === 0 ? $this->open : $this->isLockedOrOpen($depth - 1);
    }

    private function isLockedOrOpen(int $depth): bool
    {
        return $depth !== 0 && $this->isOpenOrLocked($depth - 1) || $this->isLocked();
    }

    private function isOpenInside(): bool
    {
        return (fn (): bool => $this->open)();
    }

    private function isNamed(): bool
    {
        return (bool) $this->{$this->field};
    }

    private function isWatched(): bool
    {
        return watched($this) && $this->open;
    }

    private function isReferenced(int $depth): bool
    {
        if ($depth > 1) {
            $uses = &$this->uses;
            $uses = $depth;
        }

        return $this->open;
    }

    private function isHooked(): bool
    {
        return $this->hooked;
    }

    private function isLockedToo(): bool
    {
        return $this->isLocked() || $this->open;
    }

    private function isFramed(): bool
    {
        return parent::isLocked() || $this->open;
    }

    public function shut(int $force): int
    {
        if ($force > 1) {
            $this->open = false;
        }

        return $force;
    }

    private function shutTwice(int $force): int
    {
        return $this->shut($force) + $this->shut($force);
    }

    private function key(int $force): ?Key
    {
        if ($this->key === null && $force > 1) {
            $this->key = new Key();
        }

        return $this->key;
    }

    private function count(int $uses): int
    {
        if ($uses > 1) {
            $this->uses = $uses;
        }

        return $uses;
    }

    public function afterItsProperty(int $force): void
    {
        if ($this->isOpen()) {
            $this->shut($force);
            echo $this->isOpen() ? 'open' : 'shut';
        }
    }

    public function afterAWriteThroughAnotherCall(int $force): void
    {
        if ($this->isOpen()) {
            $this->shutTwice($force);
            echo $this->isOpen() ? 'open' : 'shut';
        }
    }

    public function readThroughAnotherCall(int $force): void
    {
        if ($this->isReady()) {
            $this->shut($force);
            echo $this->isReady() ? 'open' : 'shut';
        }
    }

    public function readThroughCallsInACircle(int $force): void
    {
        if ($this->isEvenOpen(4)) {
            $this->shut($force);
            echo $this->isEvenOpen(4) ? 'open' : 'shut';
        }
    }

    public function readInAClosure(int $force): void
    {
        if ($this->isOpenInside()) {
            $this->shut($force);
            echo $this->isOpenInside() ? 'open' : 'shut';
        }
    }

    public function readInATrait(int $force): void
    {
        if ($this->isHeld()) {
            $this->letGo($force);
            echo $this->isHeld() ? 'held' : 'let go';
        }
    }

    public function afterItself(int $force): void
    {
        if ($this->key($force) !== null) {
            echo $this->key($force)->name;
        }
    }

    public function afterAnotherProperty(int $force): void
    {
        if ($this->isOpen()) {
            $this->count($force);
            echo $this->isOpen() ? 'open' : 'shut';
        }
    }

    public function readByAnUnknownName(int $force): void
    {
        if ($this->isNamed()) {
            $this->shut($force);
            echo $this->isNamed() ? 'open' : 'shut';
        }
    }

    public function readWhereThisIsHandedOut(int $force): void
    {
        if ($this->isWatched()) {
            $this->shut($force);
            echo $this->isWatched() ? 'open' : 'shut';
        }
    }

    public function readThroughAReference(int $force): void
    {
        if ($this->isReferenced(2)) {
            $this->shut($force);
            echo $this->isReferenced(2) ? 'open' : 'shut';
        }
    }

    public function readThroughAHook(int $force): void
    {
        if ($this->isHooked()) {
            $this->shut($force);
            echo $this->isHooked() ? 'open' : 'shut';
        }
    }

    public function readBesideAnInheritedMethod(int $force): void
    {
        if ($this->isLockedToo()) {
            $this->shut($force);
            echo $this->isLockedToo() ? 'open' : 'shut';
        }
    }

    public function readBesideAnInheritedMethodInACircle(int $force): void
    {
        if ($this->isOpenOrLocked(4)) {
            $this->shut($force);
            echo $this->isOpenOrLocked(4) ? 'open' : 'shut';
        }
    }

    public function readBesideAMethodOfTheParent(int $force): void
    {
        if ($this->isFramed()) {
            $this->shut($force);
            echo $this->isFramed() ? 'open' : 'shut';
        }
    }
}

function passed(Door $door, int $force): void
{
    if ($door->isOpen()) {
        $door->shut($force);
        echo $door->isOpen() ? 'open' : 'shut';
    }
}

final class Lamp
{
    private bool $on = true;

    public function switch(): \Closure
    {
        return function (string $name): void {
            $this->$name();
        };
    }

    private function isOn(): bool
    {
        return $this->on;
    }

    private function turnOff(int $force): int
    {
        if ($force > strlen('off')) {
            $this->on = false;
        }

        return $force;
    }

    public function afterItsProperty(int $force): void
    {
        if ($this->isOn()) {
            $this->turnOff($force);
            echo $this->isOn() ? 'on' : 'off';
        }
    }

    public function propertyWritten(int $force): void
    {
        if ($this->on) {
            $this->turnOff($force);
            echo $this->on ? 'on' : 'off';
        }
    }
}
