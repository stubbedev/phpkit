<?php

/**
 * @param string[] $name
 * @return non-empty-string
 */
function preparedName(array $name): string
{
    if (empty($name)) {
        throw new \InvalidArgumentException();
    }

    return implode('\\', $name);
}
