<?php

namespace MagicWrites;

class HandlesCalls
{
    protected ?int $x = null;

    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): void
    {
        $this->x = 1;
    }
}

final class CallsUnnamed
{
    private ?int $x = null;

    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): void
    {
        $this->x = 1;
    }

    public function call(): ?int
    {
        $this->x = null;
        $this->unknown();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

final class CallsUnnamedGiving
{
    private ?int $x = null;

    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): mixed
    {
        $this->x = 1;

        return $name;
    }

    public function call(): ?int
    {
        $this->x = null;
        $this->unknown();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

final class CallsUnnamedThrough
{
    private ?int $x = null;

    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): void
    {
        $this->x = 1;
    }

    private function through(): void
    {
        $this->unknown();
    }

    public function call(): ?int
    {
        $this->x = null;
        $this->through();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

/** @method void documented() */
final class CallsDocumented
{
    private ?int $x = null;

    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): void
    {
        $this->x = 1;
    }

    private function through(): void
    {
        $this->documented();
    }

    public function call(): ?int
    {
        $this->x = null;
        $this->documented();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }

    public function calls(): ?int
    {
        $this->x = null;
        $this->through();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

final class CallsStaticUnnamed
{
    private static ?int $x = null;

    /** @param array<mixed> $arguments */
    public static function __callStatic(string $name, array $arguments): void
    {
        self::$x = 1;
    }

    private static function through(): void
    {
        self::unknown();
    }

    public static function call(): ?int
    {
        self::$x = null;
        self::unknown();

        if (self::$x !== null) {
            return self::$x;
        }

        return null;
    }

    public static function calls(): ?int
    {
        self::$x = null;
        self::through();

        if (self::$x !== null) {
            return self::$x;
        }

        return null;
    }
}

final class CallsStaticOnThis
{
    private ?int $x = null;

    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): void
    {
        $this->x = 1;
    }

    public function call(): ?int
    {
        $this->x = null;
        self::unknown();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

final class Reads
{
    private ?int $x = null;

    public function __get(string $name): mixed
    {
        $this->x = 1;

        return $name;
    }

    private function through(): void
    {
        $read = $this->missing;
    }

    public function call(): ?int
    {
        $this->x = null;
        $read = $this->missing;

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }

    public function calls(): ?int
    {
        $this->x = null;
        $this->through();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

final class Writes
{
    private ?int $x = null;

    public function __set(string $name, mixed $value): void
    {
        $this->x = 1;
    }

    private function through(): void
    {
        $this->missing = 1;
    }

    public function call(): ?int
    {
        $this->x = null;
        $this->missing = 1;

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }

    public function calls(): ?int
    {
        $this->x = null;
        $this->through();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

final class Invokes
{
    private ?int $x = null;

    public function __invoke(): void
    {
        $this->x = 1;
    }

    private function through(): void
    {
        $this();
    }

    public function call(): ?int
    {
        $this->x = null;
        $this();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }

    public function calls(): ?int
    {
        $this->x = null;
        $this->through();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

final class CallsUnnamedOnAnother
{
    private ?int $x = null;

    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): void
    {
        $this->x = 1;
    }

    public function call(): ?int
    {
        $other = new self();
        $other->x = null;
        $other->unknown();

        if ($other->x !== null) {
            return $other->x;
        }

        return null;
    }
}

final class CallsUnnamedOfParent extends HandlesCalls
{
    private function through(): void
    {
        $this->unknown();
    }

    public function call(): ?int
    {
        $this->x = null;
        $this->through();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

final class CallsUnnamedAtTimes
{
    private ?int $x = null;

    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): mixed
    {
        $this->x = 1;

        return $name;
    }

    private function through(): string
    {
        $this->unknown();

        return 'a';
    }

    public function call(): ?int
    {
        $this->x = null;
        $this->through();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}
