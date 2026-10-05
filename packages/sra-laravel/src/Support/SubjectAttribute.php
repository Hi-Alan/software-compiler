<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Support;

use Illuminate\Database\Eloquent\Model;
use Stringable;
use Traversable;

/**
 * Reads a list-valued fact about a subject from the subject object itself.
 *
 * This is the no-hook path: what a host gets when it configures neither
 * AuthzHooks::userRoles nor a RoleGrantSource callback. It is deliberately the
 * same question the documented closures answer (`fn ($user) => $user->roles`),
 * so configuring the hook or relying on the default cannot disagree about who
 * the subject is.
 *
 * Why not `property_exists($user, 'roles')`: that asks whether `roles` is a
 * declared PHP property, which is a different question from "does this subject
 * have roles". An Eloquent model keeps its columns in an internal array and
 * serves them through __get, so `property_exists` is false for every one of them
 * — including a `roles` column listed in $fillable and $casts. Probing for a
 * property therefore reported "this subject has no roles" for subjects that
 * plainly had them, and the field axis then dropped every readable_by field for
 * every reader. Silent, and indistinguishable from a working deny.
 */
final class SubjectAttribute
{
    /**
     * The subject's value for one attribute, as a list of strings.
     *
     * An empty list is the answer for a subject that has none, and for a
     * subject this cannot read one for. That conflates "no roles" with
     * "cannot tell", which is why the caller is documented as fail-closed here
     * and the loud failure belongs at wiring time, not in a response path.
     *
     * @return list<string>
     */
    public static function strings(mixed $subject, string $attribute): array
    {
        if (! is_object($subject)) {
            return [];
        }

        $value = $subject instanceof Model
            ? $subject->getAttribute($attribute)
            : ($subject->{$attribute} ?? null);

        if ($value instanceof Traversable) {
            $value = iterator_to_array($value);
        }

        if (is_string($value)) {
            $value = [$value];
        }

        if (! is_array($value)) {
            return [];
        }

        $strings = [];
        foreach ($value as $item) {
            // A relation of models would otherwise reach strval() and fatal.
            // Dropping it denies the field, which is the safe direction.
            if (is_scalar($item) || $item instanceof Stringable) {
                $strings[] = (string) $item;
            }
        }

        return $strings;
    }
}
