<?php

namespace ThrowingHookOverrides;

class Base
{
    public int $size = 1;

    public int $read {
        /** @throws \RuntimeException */
        get => throw new \RuntimeException('x');
    }

    public int $written = 0 {
        /** @throws \LogicException */
        set => throw new \LogicException('x');
    }
}

interface Sized
{
    public int $size { get; }
}

final class Failing extends Base
{
    public int $size {
        /** @throws \RuntimeException */
        get => throw new \RuntimeException('x');
    }

    public int $written {
        /** @throws \RuntimeException */
        get => throw new \RuntimeException('x');
        /** @throws \DomainException */
        set => throw new \DomainException('x');
    }
}

final class Narrower extends Base
{
    public int $size { get => 2; }

    public int $read {
        /** @throws \UnexpectedValueException */
        get => throw new \UnexpectedValueException('x');
    }
}

trait FailingSize
{
    public int $size {
        /** @throws \RuntimeException */
        get => throw new \RuntimeException('x');
    }
}

final class Traited implements Sized
{
    use FailingSize;
}

class Alone
{
    public int $size {
        /** @throws \RuntimeException */
        get => throw new \RuntimeException('x');
    }
}

final class Adopting extends Alone implements Sized {}

final class Constructed implements Sized
{
    public function __construct(
        public int $size {
            /** @throws \LogicException */
            get => $this->size > 0 ? throw new \LogicException('x') : $this->size;
        },
    ) {}
}

function sized(Base $base): int
{
    return $base->size;
}

function measured(Sized $sized): int
{
    return $sized->size;
}
