<?php

namespace ComputedOffsets;

/**
 * @param list<string> $types
 * @return list<string>
 */
function grouped(array $types): array
{
    $typesMap = [];
    foreach ($types as $type) {
        $typesMap[strtolower($type)][$type] = $type;
    }
    if (isset($typesMap['array'])) {
        return array_values($typesMap['array']);
    }
    return [];
}
