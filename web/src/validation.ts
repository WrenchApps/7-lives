export const passwordHint =
  "Use de 6 a 128 caracteres, com uma letra minúscula, uma maiúscula e um símbolo (ex. !, @ ou #).";

export function validate(
  email: string,
  password: string,
  confirmation?: string,
) {
  const errors: Record<string, string> = {};
  const address = email.trim();
  if (
    address.length > 254 ||
    !/^[a-z0-9_+%-]+(\.[a-z0-9_+%-]+)*@[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$/i.test(
      address,
    )
  )
    errors.email = "Digite um e-mail válido.";
  if (!password) errors.password = "Digite sua senha.";
  if (confirmation !== undefined) {
    const length = Array.from(password).length;
    if (
      length < 6 ||
      length > 128 ||
      !/\p{Ll}/u.test(password) ||
      !/\p{Lu}/u.test(password) ||
      !/[\p{P}\p{S}]/u.test(password)
    )
      errors.password = passwordHint;
    if (confirmation !== password)
      errors.confirmation = "As senhas precisam ser iguais.";
  }
  return errors;
}
