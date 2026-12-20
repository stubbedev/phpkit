<?php

namespace LoopEntry;

final class Concat
{
    public function __construct(public Concat|string $left, public string $right)
    {
    }
}

final class Joiner
{
    public function join(string ...$parts): Concat
    {
        $count = count($parts);
        if ($count < 2) {
            throw new \LogicException('Expected at least two parts');
        }

        $joined = $parts[0];
        for ($i = 1; $i < $count; $i++) {
            $joined = new Concat($joined, $parts[$i]);
        }

        return $joined;
    }

    /** @param non-empty-list<string> $parts */
    public function each(array $parts): Concat
    {
        $joined = '';
        foreach ($parts as $part) {
            $joined = new Concat($joined, $part);
        }

        return $joined;
    }
}
