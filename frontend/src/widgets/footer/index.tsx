"use cache";

export async function Footer() {
  return (
    <footer className="bg-gray-800 text-white py-4">
      <div className="container mx-auto text-center">
        <p className="text-sm">
          {/* &copy; {new Date().getFullYear()} HCMUT. All rights reserved. */}
        </p>
        <p className="text-xs mt-2">Developed by HCMUT</p>
      </div>
    </footer>
  );
}
