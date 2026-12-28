<?php
namespace Agreed\Searched;

final class Command
{
    /** @var array<mixed> */
    private array $arguments = [];

    public function untyped(array $arguments): int
    {
        $at = array_search('STREAMS', $arguments, true);
        \Agreed\shown($at);
        if ($at === false) { return 0; }
        \Agreed\shown($at);
        return $at + 1;
    }

    /** @param array<string> $arguments */
    public function keyless(array $arguments): int
    {
        $at = array_search('STREAMS', $arguments, true);
        \Agreed\shown($at);
        return $at === false ? 0 : $at + 1;
    }

    /** @param list<string> $arguments */
    public function listed(array $arguments): int
    {
        $at = array_search('STREAMS', $arguments, true);
        \Agreed\shown($at);
        return $at === false ? 0 : $at + 1;
    }

    /** @param array<string, string> $arguments */
    public function named(array $arguments): string
    {
        $at = array_search('STREAMS', $arguments, true);
        \Agreed\shown($at);
        return $at === false ? '' : $at;
    }

    public function own(): int
    {
        $at = array_search('STREAMS', $this->arguments);
        \Agreed\shown($at);
        if ($at === false) { return 0; }
        $i = $at + 1;
        return \is_string($this->arguments[$i]) ? 1 : 2;
    }

    public function keyed(array $arguments): int
    {
        $first = array_key_first($arguments);
        \Agreed\shown($first);
        $sum = 0;
        foreach ($arguments as $key => $value) { $sum = $key + 1; }
        foreach (array_keys($arguments) as $key) { $sum = $key + 1; }
        return $sum;
    }

    public function cast(array $arguments): int
    {
        $at = array_search('STREAMS', $arguments, true);
        return \is_int($at) ? $at + 1 : 0;
    }
}
