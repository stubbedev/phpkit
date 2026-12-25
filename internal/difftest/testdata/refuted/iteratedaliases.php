<?php

use Symfony\Component\Console\Command\Command;

return (new Command('a'))->setAliases(new ArrayIterator(['b']))->getAliases() === ['b']
    && (new Command('a'))->setAliases(['key' => 'b'])->getAliases() === ['key' => 'b'];
