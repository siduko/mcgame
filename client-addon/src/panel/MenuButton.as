package
{
    import flash.events.MouseEvent;
    import flash.system.ApplicationDomain;
    import flash.utils.getQualifiedClassName;

    public class MenuButton
    {
        private static const ROW:int = 28;

        private var menu:Object;
        private var owner:Object;
        private var button:Object;

        public function attach(domain:ApplicationDomain, text:String, onClick:Function):Boolean
        {
            owner = find(Object(domain.getDefinition("mx.core.Application")).application);
            if (owner == null)
            {
                return false;
            }
            var last:Object = owner.flyBtn;
            var ButtonType:Class = last.constructor;
            menu = last.parent;
            button = new ButtonType();
            button.styleName = last.styleName;
            button.label = text;
            button.setStyle("left", 6);
            button.setStyle("right", 6);
            button.y = last.y + ROW;
            button.addEventListener(MouseEvent.CLICK, onClick);
            menu.addChild(button);
            resize(ROW);
            return true;
        }

        public function detach():void
        {
            if (button != null)
            {
                menu.removeChild(button);
                resize(-ROW);
                button = null;
            }
        }

        private function resize(delta:int):void
        {
            menu.height = menu.height + delta;
            owner.height = owner.height + delta;
        }

        private function find(node:Object):Object
        {
            if (getQualifiedClassName(node).indexOf("MiniMapCanvas") >= 0 && node.flyBtn != null)
            {
                return node;
            }
            if (!node.hasOwnProperty("numChildren"))
            {
                return null;
            }
            for (var i:int = 0; i < node.numChildren; i++)
            {
                var child:Object = node.getChildAt(i);
                var found:Object = child == null ? null : find(child);
                if (found != null)
                {
                    return found;
                }
            }
            return null;
        }
    }
}
