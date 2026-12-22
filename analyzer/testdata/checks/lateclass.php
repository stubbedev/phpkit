<?php

declare(strict_types=1);

namespace Checks\LateClass;

interface Marker
{
}

final class Unrelated
{
    public function takesObject(object $object): void
    {
        echo $object::class;
    }
}

class Base
{
    public static ?int $count = 0;

    public ?int $size = 0;

    public function touch(): void
    {
        $this->size = 1;
    }

    public static function touchStatic(): void
    {
        self::$count = 1;
    }

    public function compare(): void
    {
        if (static::class === Child::class) {
            if (static::class === Child::class) {
                echo 1;
            }
            if (static::class === Other::class) {
                echo 2;
            }
            if (static::class !== Child::class) {
                echo 3;
            }
            if (static::class == Child::class) {
                echo 4;
            }
        }
        if (static::class === Unrelated::class) {
            echo 5;
        }
        if (static::class === Marker::class) {
            echo 6;
        }
        if (static::class === '') {
            echo 7;
        }
    }

    public function either(): void
    {
        if (static::class === Child::class || static::class === Other::class) {
            if (static::class === Child::class) {
                echo 1;
            }
            if (static::class === self::class) {
                echo 2;
            }
        }
        if (static::class !== Child::class) {
            if (static::class === Child::class) {
                echo 3;
            }
        }
    }

    public function written(Unrelated $unrelated): void
    {
        if (static::class !== Child::class) {
            return;
        }
        $this->touch();
        if (static::class === Child::class) {
            echo 1;
        }
        if (static::class !== Child::class) {
            return;
        }
        static::touchStatic();
        if (static::class === Child::class) {
            echo 2;
        }
        if (static::class !== Child::class) {
            return;
        }
        $unrelated->takesObject($this);
        if (static::class === Child::class) {
            echo 3;
        }
    }

    public function captured(): void
    {
        if (static::class !== Child::class) {
            return;
        }
        $arrow = fn (): bool => static::class === Child::class;
        $closure = function (): bool {
            return static::class === Child::class;
        };
        echo $arrow(), $closure();
    }

    public function counted(): int
    {
        if (static::$count === null) {
            return 0;
        }
        $this->touch();

        return static::$count;
    }

    /** @param class-string $class */
    public function truthy(string $class): void
    {
        if ($class) {
            echo 1;
        }
        if (static::class) {
            echo 2;
        }
        echo $class ? 1 : 2;
        if (empty($class)) {
            echo 3;
        }
    }

    /** @param class-string<Base> $class */
    public function named(string $class): void
    {
        if ($class === Marker::class) {
            echo 1;
        }
        if ($class === 'nope') {
            echo 2;
        }
        if ($class === Unrelated::class) {
            echo 3;
        }
        if ($class === '') {
            echo 4;
        }
    }
}

class Child extends Base
{
}

final class Other extends Base
{
    public function itself(): void
    {
        if (static::class === self::class) {
            echo 1;
        }
        if (static::class === Base::class) {
            echo 2;
        }
    }
}
