<?php

declare(strict_types=1);

namespace PlainProperties;

final class Ends
{
    public function __construct(private \Closure $then)
    {
    }

    public function __destruct()
    {
        ($this->then)();
    }
}

class Plain
{
    private static array $known = [];

    private array $parts = [];

    public static function recalled(string $key): bool
    {
        if (isset(self::$known[$key])) {
            $value = self::$known[$key];
            unset(self::$known[$key]);
            self::$known[$key] = $value;

            return isset(self::$known[$key]);
        }

        return false;
    }

    public static function keep(string $key, bool $found): bool
    {
        if (count(self::$known) > 1000) {
            self::$known = array_slice(self::$known, 500, null, true);
        }

        return self::$known[$key] = $found;
    }

    public function counted(string $packed): bool
    {
        $parts = unpack('L*', $packed) ?: [1 => 1, 2 => 2];
        $parts[] = (int) $packed | 4;
        $this->parts = $parts;
        if (!isset($this->parts[1], $this->parts[2])) {
            return false;
        }
        $this->parts[2] = 3;

        return isset($this->parts[1]);
    }
}

class Filled
{
    private array $held = [];

    public function hold(string $key, mixed $value): void
    {
        $this->held[$key] = $value;
    }

    public function reset(): void
    {
        $this->held = [];
    }

    public function replaced(): bool
    {
        if (!isset($this->held['a'], $this->held['b'])) {
            return true;
        }
        $this->held['a'] = 1;

        return isset($this->held['b']);
    }
}

class Lent
{
    private array $held = [];

    public function &items(): array
    {
        return $this->held;
    }

    public function reset(): void
    {
        $this->held = [];
    }

    public function replaced(): bool
    {
        if (!isset($this->held['a'], $this->held['b'])) {
            return true;
        }
        $this->held['a'] = 1;

        return isset($this->held['b']);
    }
}

class Promoted
{
    public function __construct(private array $held)
    {
    }

    public function reset(): void
    {
        $this->held = [];
    }

    public function replaced(): bool
    {
        if (!isset($this->held['a'], $this->held['b'])) {
            return true;
        }
        $this->held['a'] = 1;

        return isset($this->held['b']);
    }
}

class Gathered
{
    private array $held = [];

    /** @param list<Ends> $all */
    public function gather(array $all): void
    {
        $held = ['b' => 1];
        foreach ($all as $one) {
            $held['a'] = $one;
        }
        $this->held = $held;
    }

    public function reset(): void
    {
        $this->held = [];
    }

    public function replaced(): bool
    {
        if (!isset($this->held['a'], $this->held['b'])) {
            return true;
        }
        $this->held['a'] = 1;

        return isset($this->held['b']);
    }
}

final class Box
{
    public array $held = [];
}

class Swapped
{
    private array $held = [];

    public function take(Box $box): void
    {
        $from = $box;
        $held = $from->held;
        $from = $this;
        $from->held = $held;
    }

    public function reset(): void
    {
        $this->held = [];
    }

    public function replaced(): bool
    {
        if (!isset($this->held['a'], $this->held['b'])) {
            return true;
        }
        $this->held['a'] = 1;

        return isset($this->held['b']);
    }
}
