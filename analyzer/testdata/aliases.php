<?php
namespace Aliases;

class Connection
{
    public ?Connection $connectionOfTheRepository = null;
    public ?Connection $nextConnectionOfTheRepository = null;

    public function __set(string $name, mixed $value): void {}

    public function call(): void {}
}

function connect(Connection $repositoryOfTheApplication): void
{
    /* repeated */
}
