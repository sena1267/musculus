import { Button } from "@/components/ui/button";
import { Plus } from "lucide-react";

function App() {
  return (
    <>
      <h1 className="text-2xl font-bold">musculus</h1>
      <Button className="h-12 w-full">
        <Plus />
        種目を追加
      </Button>
    </>
  );
}

export default App;
