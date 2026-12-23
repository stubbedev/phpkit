<?php

namespace App;

function services(): void
{
    $container = \container();
    $mailer = $container->getService('mailer');
    $clock = $container->getService('clock');
    $byName = $container->getByName('named');
    $has = $container->hasService('mailer');
    $byType = $container->getByType(Mailer::class);
    $maybe = $container->getByType(\ArrayObject::class, false);
}
