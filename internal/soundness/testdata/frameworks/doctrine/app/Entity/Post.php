<?php

namespace App\Entity;

use Doctrine\ORM\Mapping as ORM;

#[ORM\Entity]
class Post
{
    #[ORM\Id]
    #[ORM\GeneratedValue]
    #[ORM\Column]
    public int $id;

    #[ORM\Column]
    public int $views = 3;

    public function __construct(
        #[ORM\Column]
        public string $title,
        #[ORM\ManyToOne(inversedBy: 'posts')]
        #[ORM\JoinColumn(nullable: false)]
        public User $author,
    ) {
    }
}
