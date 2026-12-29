<?php

namespace AssignedMembers;

use function PHPStan\dumpType;

final class Links
{
    private string|\Closure|null $format = null;
    /** @var array<string, \Closure|string|null> */
    private array $all = [];
    private static string|\Closure|null $shared = null;

    public function __construct(string|\Closure|null $format)
    {
        $this->format = self::$shared = $this->all['a'] = $format;
    }

    private function made(): ?string
    {
        return is_string($this->format) ? $this->format : null;
    }

    public function guarded(): string
    {
        if ($this->format && (!$this->format instanceof \Closure || $this->format = $this->made())) {
            dumpType($this->format);

            return $this->format;
        }

        return '';
    }

    public function present(self $other): void
    {
        if ($other->format !== null && (!$other->format instanceof \Closure || $other->format = $this->made())) {
            dumpType($other->format);
        }
        if (self::$shared && (!self::$shared instanceof \Closure || self::$shared = $this->made())) {
            dumpType(self::$shared);
        }
        if ($this->all['a'] && (!$this->all['a'] instanceof \Closure || $this->all['a'] = $this->made())) {
            dumpType($this->all['a']);
        }
    }

    public function failed(): void
    {
        if (null === $this->format || $this->format instanceof \Closure && !$this->format = $this->made()) {
            return;
        }
        dumpType($this->format);
    }

    /** @param array{k: \Closure|string|null} $shape */
    public function offsets(array $shape): void
    {
        if ($shape['k'] && (!$shape['k'] instanceof \Closure || $shape['k'] = $this->made())) {
            dumpType($shape['k']);
            dumpType($shape);
        }
    }

    public function mayBeNull(bool $flag): void
    {
        if ($flag && (!$this->format instanceof \Closure || $this->format = $this->made())) {
            dumpType($this->format);
        }
        dumpType($this->format);
    }

    public function otherObject(self $one, self $two): void
    {
        if ($one->format && (!$one->format instanceof \Closure || ($one = $two) && $one->format = $this->made())) {
            dumpType($one->format);
        }
    }

    public function readNext(int $n): bool
    {
        return $this->format && (!$this->format instanceof \Closure || $this->format = $this->made()) && strlen($this->format) > $n;
    }

    public function readNextOtherwise(int $n): bool
    {
        return !$this->format || $this->format instanceof \Closure && !($this->format = $this->made()) || strlen($this->format) > $n;
    }
}
