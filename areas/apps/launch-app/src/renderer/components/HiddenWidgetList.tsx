import { registeredWidgets } from "../data/WidgetRegistry";
import { gridItem } from "../Layout";

export interface HiddenProps{
    hidden: gridItem[],
    show: (item: gridItem) => void
}

function TruncatedText(text: string) {
  if (!text) return null;

  const displayText = text.length > 30
    ? `${text.slice(0, 30)}...` 
    : text;

  return <span title={text}>{displayText}</span>;
}

export default function HiddenWidgetList(props: HiddenProps){

    return (
        <>
            {props.hidden.length > 0 && <div className="hidden_list_container">
                <details name="hidden_widgets">
                    <summary>Hidden Widgets</summary>
                <table className="hidden-widgets-list">
                    <thead>
                        <tr>
                            <th scope="col">Component</th>
                            <th scope="col">Type</th>
                            <th scope="col">Channels</th>
                            <th scope="col">Show</th>
                        </tr>
                    </thead>
                    <tbody>
                        {props.hidden.map((item) => 
                            <tr key={`hidden_widget_${item.id}`}>
                                <th scope="row">{item.widgetConfig.title ?? "Component"}</th>
                                <td>{registeredWidgets[item.widgetConfig.kind]?.displayName ?? "Unknown Type"}</td>
                                {
                                    /**
                                     * Here we use the raw channel ID because the operator might share the same layout
                                     * for different testings and sources and therefore it might be natual to have unknown
                                     * channels (they come from another testing bench). 
                                     * 
                                     * To preserve unknown channels we use their raw IDs here.
                                     */
                                }
                                <td>{TruncatedText(item.widgetConfig.signalId.join("|"))}</td>
                                <td>
                                    <button
                                        type="button"
                                        aria-label={`Show ${item.widgetConfig.title}`}
                                        onClick={() => props.show(item)}
                                    >
                                        Show
                                    </button>
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
                </details>
                </div>}
        </>
    )
}