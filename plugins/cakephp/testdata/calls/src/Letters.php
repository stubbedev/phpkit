<?php

namespace App;

use Cake\Event\EventListenerInterface;
use Cake\Mailer\Mailer;

final class Letters extends Mailer implements EventListenerInterface
{
    public function welcome(): void
    {
    }

    public function implementedEvents(): array
    {
        return ['Article.viewed' => 'onViewed'];
    }

    public function onViewed(): void
    {
    }
}
