<?php

namespace App\Entity;

use App\Repository\UserRepository;
use Doctrine\Common\Collections\ArrayCollection;
use Doctrine\Common\Collections\Collection;
use Doctrine\DBAL\Types\Types;
use Doctrine\ORM\Mapping as ORM;

#[ORM\Entity(repositoryClass: UserRepository::class)]
class User
{
    #[ORM\Id]
    #[ORM\GeneratedValue]
    #[ORM\Column]
    public int $id;

    #[ORM\Column(nullable: true)]
    public ?string $nickname = null;

    #[ORM\Column(type: Types::DECIMAL, precision: 8, scale: 2)]
    public string $balance = '1.50';

    #[ORM\Column]
    public bool $active = true;

    #[ORM\Column]
    public float $score = 1.5;

    #[ORM\Column]
    public Status $status = Status::Active;

    /** @var array<string, int> */
    #[ORM\Column(type: Types::JSON)]
    public array $settings = ['a' => 1];

    #[ORM\Column]
    public \DateTimeImmutable $createdAt;

    /** @var Collection<int, Post> */
    #[ORM\OneToMany(targetEntity: Post::class, mappedBy: 'author', cascade: ['persist'])]
    public Collection $posts;

    public function __construct(
        #[ORM\Column]
        public string $email,
    ) {
        $this->createdAt = new \DateTimeImmutable('2026-01-01');
        $this->posts = new ArrayCollection();
    }
}
