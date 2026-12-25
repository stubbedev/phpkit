<?php

declare(strict_types=1);

final class ListedItem
{
    public function count(): int
    {
        return 1;
    }
}

final class ListedItems
{
    /** @var array|ListedItem[] */
    private array $items;

    /** @param array|ListedItem[] $items */
    public function __construct(array $items)
    {
        $this->items = $items;
    }

    public function first(): ListedItem
    {
        return $this->items[0];
    }

    /** @return ListedItem[]|array */
    public function all(): array
    {
        return $this->items;
    }

    public function total(): int
    {
        $total = 0;
        foreach ($this->all() as $item) {
            $total += $item->count();
        }

        return $total;
    }
}

function countedItem(ListedItem $item): int
{
    return $item->count();
}

/**
 * @param array|ListedItem[] $besideArray
 * @param ListedItem[] $alone
 * @param iterable|ListedItem[] $besideIterable
 * @param array<string, ListedItem>|ListedItem[] $besideTyped
 * @param string|ListedItem[] $besideText
 */
function countedItems(array $besideArray, array $alone, iterable $besideIterable, array $besideTyped, string|array $besideText): int
{
    $total = 0;
    foreach ($besideArray as $item) {
        $total += countedItem($item);
    }
    foreach ($alone as $item) {
        $total += countedItem($item);
    }
    foreach ($besideIterable as $item) {
        $total += countedItem($item);
    }
    foreach ($besideTyped as $item) {
        $total += countedItem($item);
    }
    if (is_array($besideText)) {
        foreach ($besideText as $item) {
            $total += countedItem($item);
        }
    }

    return $total;
}
