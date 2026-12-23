<?php

namespace App\Entity;

use Doctrine\ORM\Mapping as ORM;

#[ORM\Entity]
class Lorry extends Vehicle
{
    #[ORM\Column]
    public int $load = 5;
}
