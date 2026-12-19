<?php
namespace App\Entity;

use Doctrine\ORM\Mapping as ORM;

trait HasSlug
{
    #[ORM\Column]
    private string $slug;
}
