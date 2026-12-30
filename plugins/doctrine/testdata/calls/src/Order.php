<?php

namespace App;

use Doctrine\ORM\Mapping as ORM;

#[ORM\Entity]
#[ORM\HasLifecycleCallbacks]
#[ORM\EntityListeners([OrderListener::class])]
class Order
{
    #[ORM\PrePersist]
    public function stamp(): void
    {
    }

    /** @ORM\PostLoad */
    public function restore(): void
    {
    }

    public function never(): void
    {
    }
}
