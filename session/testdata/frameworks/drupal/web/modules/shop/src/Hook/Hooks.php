<?php

namespace Drupal\shop\Hook;

use Drupal\Core\Hook\Attribute\Hook;

final class Hooks
{
    #[Hook('cron')]
    public function cron(): string
    {
        return 'orders';
    }

    public function cleared(): void
    {
    }
}
