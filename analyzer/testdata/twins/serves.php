<?php

namespace Twins;

trait Serves
{
    private int $served = 0;

    public ?self $next = null;

    public function plain(string $text): string
    {
        $length = strlen($text);
        if ($length > 3) {
            return strtoupper($text) . $length;
        }

        return $this->label();
    }

    public function label(): string
    {
        return $this->label;
    }

    public function fluent(): static
    {
        $this->served++;
        $me = $this;
        $copy = clone $me;
        $copy->served = 2;

        return $copy;
    }

    public function chained(): ?self
    {
        $next = $this->fluent()->next;
        $list = [$this, $next, same($this)];
        foreach ($list as $one) {
            $one?->plain('a');
        }

        return $next;
    }

    public function closures(): \Closure
    {
        $call = fn (self $other): string => $other->label() . $this->label();
        $first = $this->plain(...);

        return static fn (int $n): string => $first((string) $n) . $n;
    }

    public function passes(): Tool
    {
        return anyTool($this);
    }

    public function passesThird(): string
    {
        return onlyThird($this);
    }

    public function asksThird(): string
    {
        return $this instanceof Fourth ? $this->label() : 'other';
    }

    public function namesClass(): int
    {
        return strlen(static::class) + strlen(self::class);
    }

    public function shortName(): string
    {
        return substr(self::class, 6) . __CLASS__;
    }

    public function comparesLast(Registry $registry): bool
    {
        $last = $registry->last();

        return $last === $this || $last?->fluent() === null;
    }

    public function wrong(): string
    {
        $this->absent();
        $this->plain(1, 2);

        return $this->missing . $this->toArray()['name'];
    }

    public function extended(): string
    {
        return $this->magicLabel() . $this->hinted;
    }

    public function anonymous(): object
    {
        $self = $this;

        return new class ($self) {
            public function __construct(public object $of)
            {
            }
        };
    }

    public function parents(): array
    {
        $all = parent::toArray();
        unset($all['name']);

        return $all + ['own' => $this->served];
    }

    abstract protected function handle(string $input): string;
}
