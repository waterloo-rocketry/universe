// ============================================================
// $title
// ============================================================

export const $name = {
$entries
} as const

export const ${name}_schema = z.nativeEnum($name)
export type ${name} = z.infer<typeof ${name}_schema>
