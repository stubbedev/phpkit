<?php
namespace App\Service;

use App\Entity\Post;
use App\Entity\User;
use Doctrine\ORM\EntityManagerInterface;

function criteria(EntityManagerInterface $em, User $user, Post $post): void
{
    $users = $em->getRepository(User::class);
    $known = $users->findBy(['email' => 'a', 'slug' => 's', 'posts' => 1], ['createdAt' => 'DESC']);
    $unknownField = $users->findBy(['password' => 'x']);
    $unknownOrder = $users->findOneBy(['email' => 'a'], ['missing' => 'ASC']);
    $named = $users->findOneBy(orderBy: ['nope' => 'ASC'], criteria: ['email' => 'a']);
    $counted = $users->count(['ghost' => 1]);
    $embedded = $users->findBy(['address.city' => 'x']);
    $bySlug = $users->findBySlug('s');
    $userTags = $user->tags;
    $postTags = $post->tags;
    $firstTag = $user->tags->first();
}

function dql(EntityManagerInterface $em): void
{
    $valid = $em->createQuery('SELECT u FROM App\Entity\User u JOIN u.posts p');
    $missing = $em->createQuery('SELECT g FROM App\Entity\Ghost g');
    $builder = $em->createQueryBuilder()->select('g')->from('App\Entity\Ghost', 'g');
}

function statements(EntityManagerInterface $em): void
{
    $qb = $em->createQueryBuilder();
    $qb->select('p');
    $qb->from(Post::class, 'p');
    $result = $qb->getQuery()->getResult();
    $qb->add('where', 'p.id = 1');
    $reset = $qb->getQuery()->getResult();
}
