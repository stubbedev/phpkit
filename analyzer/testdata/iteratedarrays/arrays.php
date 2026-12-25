<?php

/**
 * @param array<string, int> $given
 * @param \Traversable<string, int> $walked
 * @return list<array<string, int>>
 */
function iterated(array $given, \Traversable $walked): array
{
    return [iterator_to_array($given), iterator_to_array($walked)];
}
