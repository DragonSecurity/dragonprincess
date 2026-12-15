import { Link } from "react-router";
import { useTitle } from "@/lib/util";

export function NotFound() {
  useTitle("Not found");
  return (
    <div className="pt-16">
      <h1 className="text-step-4">Nothing at this address</h1>
      <p className="mt-4 text-mist">
        Try the <Link to="/projects">projects</Link>, the <Link to="/writing">writing</Link>, or the{" "}
        <Link to="/">front page</Link>.
      </p>
    </div>
  );
}
