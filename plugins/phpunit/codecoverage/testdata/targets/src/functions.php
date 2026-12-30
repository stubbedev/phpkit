<?php

namespace Shop;

function total(Priced ...$items): int
{
    return array_sum(array_map(fn (Priced $item) => $item->price(), $items));
}
