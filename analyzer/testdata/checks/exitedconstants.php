<?php

namespace ExitedConstants;

define('ExitedConstants\BASE', realpath(__DIR__));

if (BASE === false) {
    exit(1);
}

define('ExitedConstants\USER', getenv('USER'));
run();

return;

function run(): void
{
    takes(BASE);
    takes(USER);
}

function takes(string $path): void
{
    echo $path;
}

class Runner
{
    public function user(): string
    {
        return USER;
    }
}
