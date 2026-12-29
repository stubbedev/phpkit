<?php

namespace Features\StandardStreams;

function complains(string $text): void
{
    fwrite(\STDERR, $text);
    fwrite(STDOUT, $text);
}

function answer(): string
{
    return trim((string) fgets(STDIN));
}
