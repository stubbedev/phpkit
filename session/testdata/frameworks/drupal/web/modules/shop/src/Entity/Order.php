<?php

namespace Drupal\shop\Entity;

use Drupal\Core\Entity\Attribute\ContentEntityType;
use Drupal\Core\Entity\ContentEntityBase;

#[ContentEntityType(id: 'order', handlers: ['access' => 'Drupal\shop\OrderAccess'])]
final class Order extends ContentEntityBase
{
    public function shown(): string
    {
        return 'orders';
    }
}
