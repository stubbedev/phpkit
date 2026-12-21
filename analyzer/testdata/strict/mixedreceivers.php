<?php

namespace MixedReceivers;

final class File
{
    public string $name = '';

    public function path(): string
    {
        return $this->name;
    }
}

/** @param list<int>|File|null $file */
function called(array|File|null $file): string
{
    return $file->path();
}

function nullable(?File $file): string
{
    return $file->path();
}
