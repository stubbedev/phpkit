<?php

namespace PsalmStrict\IterableParams;

final class Command
{
    /** @var string[] */
    private array $aliases = [];

    /** @param string[] $aliases */
    public function named(iterable $aliases): void
    {
        $list = [];
        foreach ($aliases as $alias) {
            $list[] = $alias;
        }

        $this->aliases = \is_array($aliases) ? $aliases : $list;
    }

    /** @param iterable<string> $aliases */
    public function traversed(iterable $aliases): void
    {
        $this->aliases = \is_array($aliases) ? $aliases : iterator_to_array($aliases);
    }

    /** @return string[] */
    public function aliases(): iterable
    {
        yield from $this->aliases;
    }

    public function copy(): void
    {
        $this->named(new \ArrayIterator($this->aliases));
        $this->named($this->aliases);
        $this->traversed(new \ArrayIterator($this->aliases));
    }
}
