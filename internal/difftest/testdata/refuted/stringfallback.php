<?php

$failing = new class {
    public function __toString(): string
    {
        throw new \RuntimeException();
    }
};

return \Illuminate\Support\Str::replaceArray('?', [$failing], 'a?') === 'a?';
