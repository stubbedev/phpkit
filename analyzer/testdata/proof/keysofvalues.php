<?php

namespace KeysOfValues;

/**
 * @param list<string> $names
 * @param list<int> $numbers
 * @param list<class-string> $classes
 * @param list<array{id: string, at: int}> $rows
 */
function keyed(array $names, array $numbers, array $classes, array $rows): void
{
    var_dump(array_flip($names));
    var_dump(array_fill_keys($names, 1));
    var_dump(array_count_values($names));
    var_dump(array_column($rows, 'at', 'id'));
    var_dump(array_combine($names, $names));

    var_dump(array_flip($numbers), array_flip($classes), array_flip(['a', 'b']));
    var_dump(array_column($rows, null, 'at'), array_column($rows, 'id'));
}
