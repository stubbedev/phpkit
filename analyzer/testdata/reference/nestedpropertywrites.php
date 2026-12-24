<?php

namespace NestedPropertyWrites;

class Statics
{
    /** @var array<string, array<string, list<int>>> */
    public static array $lists = [];
    /** @var array<string, array<string, int>> */
    public static array $counts = [];

    /**
     * @param 'counts' $n
     * @param class-string<self> $c
     */
    public function throughObject(self $o, string $n, string $c): void
    {
        $o::$lists['a']['b'][] = 'x';
        $o::$counts['a']['b'] = 'x';
        $o::$$n['c']['d'] = 'x';
        $c::$counts['e']['f'] = 'x';
        $o::$lists['g']['h'][] = 1;
        $o::$counts['g']['h'] = 1;
    }

    /** @param 'lists' $n */
    public function dynamic(self $o, string $n): void
    {
        self::$$n['a']['b'][] = 'x';
        static::$$n['a']['c'][] = 'x';
        $o::$$n['a']['d'][] = 1;
    }
}

final class Holder
{
    /** @var array<string, array<string, int>> */
    public array $counts = [];

    private int $calls = 0;

    public function me(): self
    {
        ++$this->calls;
        return $this;
    }

    /** @param array<string, self> $all */
    public function throughCall(array $all): void
    {
        $this->me()->counts['a']['b'] = 'x';
        $this->me()->me()->counts['a']['b'] .= 'x';
        (new self())->counts['a']['b'] = 'x';
        $all['x']->me()->counts['a']['b'] = 'x';
        $this->me()->counts['a']['b'] = 1;
    }
}
