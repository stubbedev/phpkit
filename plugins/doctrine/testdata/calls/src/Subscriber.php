<?php

namespace App;

use Doctrine\Common\EventSubscriber;

final class Subscriber implements EventSubscriber
{
    public function getSubscribedEvents()
    {
        return ['postRemove'];
    }

    public function postRemove(object $args): void
    {
    }
}
