<?php

/** @param array<string, mixed> $options */
function keptOption(array $options): string
{
    if (isset($options['decode']) && is_string($options['decode'])) {
        $options['conditional'] = [];

        return (string) $options['decode'];
    }

    return '';
}
