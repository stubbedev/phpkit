<?php

namespace App;

use Symfony\Component\Console\Tester\CommandTester;

function runs(string $name): void
{
    $report = new CommandTester(new ReportCommand());
    $plain = $report->execute(['name' => $name]);
    $full = $report->execute([
        'name' => $name, 'format' => 'pdf', 'size' => 'a5', 'tags' => ['a', 'b'], '--force' => true, '--limit' => '3', '--page' => '2',
        '--mail' => 'x', '--mode' => 'slow', '--only' => ['x', 'y'], '--maybe' => ['z'], '--color' => true, '--no-cache' => true,
    ]);
    $bare = $report->execute(['name' => $name, '--mail' => null, '--mode' => null, '--maybe' => [null], '--no-color' => true]);
    $pages = new CommandTester(new PagesCommand());
    $defaults = $pages->execute(['files' => ['a']]);
    $given = $pages->execute(['files' => ['a', 'b'], '--depth' => '7', '--dry' => true]);
}
