import { unicodeLength } from "@/lib/text-length";

export type AddressConfirmCopy = {
  title: string;
  description: string;
  confirmLabel: string;
};

export function deleteAddressConfirmCopy(recipientName: string): AddressConfirmCopy {
  const name = recipientName.trim() || "this recipient";
  const clipped =
    unicodeLength(name) > 48 ? `${Array.from(name).slice(0, 48).join("").trimEnd()}…` : name;
  return {
    title: "Delete this address?",
    description: `This removes the shipping address for ${clipped}. Checkout will need another destination.`,
    confirmLabel: "Delete address",
  };
}
