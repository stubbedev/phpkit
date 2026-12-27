<?php

final class Slots
{
    public mixed $value = 1;
    /** @var array<string, int> */
    public array $counts = [];
}

function referencedItems(bool $flag): array
{
    $written = ['a' => 1, 'b' => 2];
    $item = &$written['a'];
    $item = 'x';
    $readBack = ['a' => 1];
    $seen = &$readBack['a'];
    $readBack['a'] = 7;
    $created = [];
    $missing = &$created['n']['m'];
    $appended = [];
    $last = &$appended[];
    $last = 2;
    $released = ['a' => 1];
    $gone = &$released['a'];
    unset($gone);
    $gone = 2;
    $replaced = ['a' => 1];
    $old = &$replaced['a'];
    $replaced = ['a' => 9];
    $nested = ['a' => ['b' => 1]];
    $outer = &$nested['a'];
    $inner = &$outer['b'];
    $inner = 'deep';
    $perhaps = ['a' => 1];
    $maybe = 0;
    if ($flag) {
        $maybe = &$perhaps['a'];
    }
    $maybe = 'q';

    return [$written, $seen, $created, $appended, $released, $old, $nested, $perhaps];
}

/** @param 'a'|'z' $name */
function referencedProperties(Slots $slots, string $name): array
{
    $slots->value = 1;
    $value = &$slots->value;
    $value = 'z';
    $slots->counts = [];
    $count = &$slots->counts[$name];
    $count = 1;

    return [$slots->value, $slots->counts];
}

/** @param list<string> $path */
function grownTree(array $path): array
{
    $tree = [];
    $current = &$tree;
    foreach ($path as $key) {
        if (!isset($current[$key])) {
            $current[$key] = [];
        }
        $current = &$current[$key];
    }
    $current = 'leaf';

    return [$tree];
}

final class SlotStore
{
    /** @var array<string, mixed> */
    private array $stored = [];

    public function append(string $name): array
    {
        $this->stored[$name] = [];
        $last = &$this->stored[$name][];
        $last = 5;

        return $this->stored[$name];
    }
}
