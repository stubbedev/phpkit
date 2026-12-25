<?php

declare(strict_types=1);

namespace CreatedContainers;

final class Cell
{
}

final class Notes
{
    /** @var \WeakMap<Cell, string>|null */
    public ?\WeakMap $held = null;

    public function put(Cell $cell): void
    {
        $this->held[$cell] = 'a';
    }

    public function putCreated(Cell $cell): void
    {
        $this->held ??= new \WeakMap();
        $this->held[$cell] = 'a';
    }
}

/** @param \WeakMap<Cell, string>|null $map */
function mapped(?\WeakMap $map, Cell $cell): void
{
    $map[$cell] = 'a';
}

/** @param \WeakMap<Cell, string>|null $map */
function tested(?\WeakMap $map, Cell $cell): void
{
    if ($map !== null) {
        $map[$cell] = 'a';
    }
}

/** @param \ArrayAccess<int, string>|null $access */
function integerKey(?\ArrayAccess $access): void
{
    $access[1] = 'a';
}

/** @param \ArrayAccess<mixed, array<string>>|null $access */
function nested(?\ArrayAccess $access, Cell $cell): void
{
    $access[$cell]['x'] = 'a';
}

/** @param \WeakMap<Cell, string>|false $map */
function failed(\WeakMap|false $map, Cell $cell): void
{
    $map[$cell] = 'a';
}

/** @return array<string> */
function created(Cell $cell): array
{
    $items = null;
    $items[$cell] = 'a';

    return $items;
}

/** @return array<string> */
function createdByUnknown(mixed $key): array
{
    $items = null;
    $items[$key] = 'a';

    return $items;
}
