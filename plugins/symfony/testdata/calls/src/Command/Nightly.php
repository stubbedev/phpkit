<?php

namespace App\Command;

use Symfony\Component\Console\Application;
use Symfony\Component\Scheduler\Attribute\AsCronTask;

#[AsCronTask('0 3 * * *', method: 'clean')]
final class Nightly
{
    public function clean(Application $console): void
    {
        $console->find('app:import');
    }
}
