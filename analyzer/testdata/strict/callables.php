<?php

namespace App\Strict;

/**
 * @param list<mixed> $values
 * @return array<int, mixed>
 */
function strings(array $values): array
{
    return array_filter($values, 'is_string');
}
