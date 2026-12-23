<?php

namespace App\Repository;

use App\Entity\User;
use Doctrine\ORM\EntityRepository;

/** @extends EntityRepository<User> */
class UserRepository extends EntityRepository
{
    /** @return list<User> */
    public function active(): array
    {
        return $this->findBy(['active' => true]);
    }

    public function named(string $nickname): ?User
    {
        return $this->findOneBy(['nickname' => $nickname]);
    }
}
