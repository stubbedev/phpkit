<?php

function held(mixed $files, string $file): mixed
{
    if (isset($files[$file])) {
        return $files[$file];
    }

    return null;
}
