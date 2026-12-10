import { Component, OnInit, Input, ViewChild, ElementRef, AfterViewChecked, ChangeDetectorRef } from '@angular/core';
import { Observable, Subscription, timer } from 'rxjs';
import { debounceTime } from 'rxjs/operators';

import { CommonModule } from '@angular/common';
import { FormsModule, ReactiveFormsModule } from '@angular/forms';

import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatMenuModule, MatMenuTrigger } from '@angular/material/menu';
import { MatTreeModule } from '@angular/material/tree';
import { MatCheckboxModule } from '@angular/material/checkbox';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatRadioModule } from '@angular/material/radio';
import { MAT_TOOLTIP_DEFAULT_OPTIONS, MatTooltipDefaultOptions, MatTooltipModule } from '@angular/material/tooltip';

import { FlatTreeControl } from '@angular/cdk/tree';
import { MatTreeFlatDataSource, MatTreeFlattener } from '@angular/material/tree';

import { Router, RouterState } from '@angular/router';

import * as tree from '../../../../tree/src/public-api'
import { IconService } from '../icon-service.service';

// Define the custom default options for the tooltips
export const myCustomTooltipDefaults: MatTooltipDefaultOptions = {
  showDelay: 500,
  hideDelay: 100,
  position: 'below',
  touchGestures: 'off',
  touchendHideDelay: 1500
}

/**
 * Food data with nested structure.
 * Each node has a name and an optional list of children.
 */
interface Node {
  name: string;
  gongNode: tree.Node;
  children?: Node[];
}

/** Flat node with expandable and level information */
interface FlatNode {
  expandable: boolean;
  name: string;
  gongNode: tree.Node;
  level: number;
}

@Component({
  selector: 'lib-tree-specific',
  imports: [
    CommonModule,
    FormsModule,
    ReactiveFormsModule,
    MatIconModule,
    MatButtonModule,
    MatTreeModule,
    MatCheckboxModule,
    MatFormFieldModule,
    MatInputModule,
    MatRadioModule,
    MatTooltipModule,
    MatMenuModule,
  ],
  providers: [
    { provide: MAT_TOOLTIP_DEFAULT_OPTIONS, useValue: myCustomTooltipDefaults }
  ],
  templateUrl: './tree-specific.component.html',
  styleUrl: './tree-specific.component.css'
})
export class TreeSpecificComponent implements OnInit, AfterViewChecked {
  static __ngt_html__ = true;

  @Input() Name: string = ""

  searchString: string = '';
  originalRootNodes: Node[] = [];
  treeSingloton?: tree.Tree;

  // Reference to the input element for node editing
  @ViewChild('nodeNameInput') nodeNameInput?: ElementRef;

  // Trigger for right-click (RMB) context menu anywhere on a tree row
  @ViewChild('rowContextMenuTrigger') rowContextMenuTrigger?: MatMenuTrigger;
  contextMenuPosition = { x: 0, y: 0 };

  // Track which node is currently being edited
  private currentEditingNode?: FlatNode;

  private _transformer = (node: Node, level: number) => {
    return {
      expandable: !!node.children && node.children.length > 0,
      gongNode: node.gongNode,
      name: node.name,
      level: level,
    };
  };

  treeControl = new FlatTreeControl<FlatNode>(
    node => node.level,
    node => node.expandable,
  );

  treeFlattener = new MatTreeFlattener(
    this._transformer,
    node => node.level,
    node => node.expandable,
    node => node.children,
  );

  dataSource = new MatTreeFlatDataSource(this.treeControl, this.treeFlattener);

  hasChild = (_: number, node: FlatNode) => node.expandable;

  public gongtreeFrontRepo?: tree.FrontRepo

  constructor(
    private gongtreeFrontRepoService: tree.FrontRepoService,
    private gongtreeCommitNbFromBackService: tree.CommitNbFromBackService,
    private gongtreePushFromFrontNbService: tree.PushFromFrontNbService,
    private gongtreeNodeService: tree.NodeService,
    private gongtreeButtonService: tree.ButtonService,
    private iconService: IconService,
    private elementRef: ElementRef,
    private cdr: ChangeDetectorRef,
  ) {
  }

  private findScrollContainer(): HTMLElement | null {
    let current: HTMLElement | null = this.elementRef.nativeElement;
    while (current) {
      if (current.scrollHeight > current.clientHeight) {
        const overflowY = window.getComputedStyle(current).overflowY;
        if (overflowY === 'auto' || overflowY === 'scroll') {
          return current;
        }
      }
      current = current.parentElement;
    }
    return this.elementRef.nativeElement.parentElement || null;
  }

  ngOnInit(): void {
    this.gongtreeFrontRepoService.connectToWebSocket(this.Name).subscribe(
      gongtreesFrontRepo => {
        this.gongtreeFrontRepo = gongtreesFrontRepo

        var treeSingloton: tree.Tree = new (tree.Tree)

        for (let instance of this.gongtreeFrontRepo.getFrontArray<tree.Tree>(tree.Tree.GONGSTRUCT_NAME)) {
          treeSingloton = instance
        }
        this.treeSingloton = treeSingloton


        if (treeSingloton.RootNodes == undefined) {
          // console.log("no nodes on tree " + this.name)
          this.cdr.markForCheck();
          return
        }

        var rootNodes = new Array<Node>()

        // register all icons
        for (let svgIcon of this.gongtreeFrontRepo.getFrontArray<tree.SVGIcon>(tree.SVGIcon.GONGSTRUCT_NAME)) {
          this.iconService.registerIcon(svgIcon.Name, svgIcon.SVG)
        }

        if (treeSingloton.RootNodes != undefined) {
          for (var nodeDB of treeSingloton.RootNodes) {
            rootNodes.push(this.gongNodeToMatTreeNode(nodeDB))
          }
        }

        const scrollContainer = this.findScrollContainer();
        const savedScrollTop = scrollContainer ? scrollContainer.scrollTop : 0;

        this.originalRootNodes = rootNodes
        this.dataSource.data = rootNodes

        // if search string is not empty, filter the tree
        const hasFocusedNode = this.hasFocusedNodeInTree(rootNodes);
        if (this.searchString) {
          this.onSearchChange()
          if (hasFocusedNode && !this.treeControl.dataNodes?.some(n => n.gongNode?.IsFocused)) {
            this.searchString = '';
            this.onSearchChange();
          }
        } else {
          this.syncTreeExpansion()
        }

        const focusedFlatNode = this.treeControl.dataNodes?.find(n => n.gongNode?.IsFocused);
        if (focusedFlatNode) {
          setTimeout(() => {
            const targetEl = this.elementRef.nativeElement.querySelector(
              `[data-gong-node-id="${focusedFlatNode.gongNode.ID}"]`
            ) as HTMLElement | null;
            if (targetEl) {
              targetEl.scrollIntoView({ behavior: 'smooth', block: 'center', inline: 'nearest' });
            }
          }, 20);
        } else if (scrollContainer && savedScrollTop > 0) {
          setTimeout(() => {
            scrollContainer.scrollTop = savedScrollTop;
          }, 0);
        }

        this.treeControl.dataNodes?.forEach(
          node => {
            if (node.gongNode && node.gongNode.IsInEditMode) {
              this.currentEditingNode = node;
            }
          }
        )

        this.cdr.markForCheck();
      }
    )
  }

  private hasFocusedNodeInTree(nodes: Node[]): boolean {
    for (const n of nodes) {
      if (n.gongNode?.IsFocused) {
        return true;
      }
      if (n.children && this.hasFocusedNodeInTree(n.children)) {
        return true;
      }
    }
    return false;
  }

  onNodeContextMenu(event: MouseEvent, node: FlatNode): void {
    if (!node?.gongNode?.Menu?.Buttons || node.gongNode.Menu.Buttons.length === 0) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();

    this.contextMenuPosition.x = event.clientX;
    this.contextMenuPosition.y = event.clientY;

    if (this.rowContextMenuTrigger) {
      if (this.rowContextMenuTrigger.menuOpen) {
        this.rowContextMenuTrigger.closeMenu();
      }
      this.rowContextMenuTrigger.menuData = { node: node };
      this.cdr.detectChanges();
      this.rowContextMenuTrigger.openMenu();
    }
  }

  private syncTreeExpansion(): void {
    let changed = true;
    while (changed) {
      changed = false;
      if (this.treeControl.dataNodes) {
        for (const node of this.treeControl.dataNodes) {
          if (node.gongNode?.IsExpanded && !this.treeControl.isExpanded(node)) {
            this.treeControl.expand(node);
            changed = true;
            break;
          } else if (!node.gongNode?.IsExpanded && this.treeControl.isExpanded(node)) {
            this.treeControl.collapse(node);
            changed = true;
            break;
          }
        }
      }
    }
  }

  // Focus on input field when a node enters edit mode
  ngAfterViewChecked() {
    if (this.nodeNameInput && this.currentEditingNode) {
      this.nodeNameInput.nativeElement.focus();
    }
  }

  gongNodeToMatTreeNode(nodeDB: tree.Node, visited: Set<tree.Node> = new Set()): Node {
    // Check if we've already visited this node
    if (visited.has(nodeDB)) {
      // Return a node without children to break the cycle
      return { name: nodeDB.Name + ' (cycle detected)', gongNode: nodeDB, children: [] };
    }

    // Mark this node as visited
    visited.add(nodeDB);

    var matTreeNode: Node = { name: nodeDB.Name, gongNode: nodeDB, children: [] };

    if (nodeDB.Children != undefined) {
      matTreeNode.children = nodeDB.Children.map(child =>
        this.gongNodeToMatTreeNode(child, visited)
      );
    }

    // Remove from visited set after processing (allows same node in different branches)
    visited.delete(nodeDB);

    return matTreeNode;
  }

  filterNodes(nodes: Node[], searchString: string): Node[] {
    if (!searchString) return nodes;

    const lowerSearch = searchString.toLowerCase();

    return nodes.map(node => {
      // Create a copy of the node
      const nodeCopy = { ...node, children: [] as Node[] };

      // Filter children recursively
      if (node.children) {
        nodeCopy.children = this.filterNodes(node.children, searchString);
      }

      // Keep this node if it matches the search OR if any of its children matched
      const matchesSearch = nodeCopy.name.toLowerCase().includes(lowerSearch);
      const hasMatchingChildren = nodeCopy.children && nodeCopy.children.length > 0;

      if (matchesSearch || hasMatchingChildren) {
        return nodeCopy;
      }

      return null;
    }).filter(node => node !== null) as Node[];
  }

  onSearchChange() {
    if (this.searchString) {
      this.dataSource.data = this.filterNodes(this.originalRootNodes, this.searchString);
      this.treeControl.expandAll();
    } else {
      this.dataSource.data = this.originalRootNodes;
      this.syncTreeExpansion();
    }
  }

  toggleNodeExpansion(node: FlatNode): void {
    node.gongNode.IsExpanded = !node.gongNode.IsExpanded

    this.gongtreeNodeService.updateFront(node.gongNode, this.Name).subscribe(
      gongtreeNode => {
        // console.log("toggleNodeExpansion: updated node")
      }
    )
  }

  // toggling behavior is controlled from the back
  toggleNodeCheckbox(node: FlatNode, event: MouseEvent): void {
    if (event) {
        node.gongNode.ClientOnY = event.clientY
    }
    node.gongNode.IsChecked = !node.gongNode.IsChecked
    this.gongtreeNodeService.updateFront(node.gongNode, this.Name).subscribe(
      gongtreeNode => {
        // Success
      }
    )
  }

  // toggling behavior is controlled from the back
  toggleNodeSecondCheckbox(node: FlatNode, event: MouseEvent): void {
    if (event) {
        node.gongNode.ClientOnY = event.clientY
    }
    node.gongNode.IsSecondCheckboxChecked = !node.gongNode.IsSecondCheckboxChecked
    this.gongtreeNodeService.updateFront(node.gongNode, this.Name).subscribe(
      gongtreeNode => {
        // Success
      }
    )
  }

  onButtonClick(event: MouseEvent, node: FlatNode, button: tree.Button) {

    console.log("onButtonClick", button.Name)
    // Stop the click event from propagating to the parent node
    event.stopPropagation();

    // Use ClientOnX and ClientOnY directly
    button.ClientOnX = event.clientX
    button.ClientOnY = event.clientY

    this.gongtreeButtonService.updateFront(button, this.Name).subscribe(
      gongtreeButton => {
        // Success
      }
    )
  }

  update(node: FlatNode) {
    // Update node name from edit field
    node.name = node.gongNode.Name;

    // Exit edit mode
    node.gongNode.IsInEditMode = false;
    this.currentEditingNode = undefined;

    this.gongtreeNodeService.updateFront(node.gongNode, this.Name).subscribe(
      gongtreeNode => {
        console.log("updated")
      }
    )
  }

  expandPathToNode(nodes: Node[], targetNode: tree.Node, nodesToUpdate: Set<tree.Node>): boolean {
    for (const node of nodes) {
      if (node.gongNode === targetNode) {
        if (!node.gongNode.IsExpanded) {
          node.gongNode.IsExpanded = true;
          nodesToUpdate.add(node.gongNode);
        }
        return true;
      }
      if (node.children && this.expandPathToNode(node.children, targetNode, nodesToUpdate)) {
        if (!node.gongNode.IsExpanded) {
          node.gongNode.IsExpanded = true;
          nodesToUpdate.add(node.gongNode);
        }
        return true;
      }
    }
    return false;
  }

  onNodeClick(node: FlatNode): void {
    if (node.gongNode.IsInEditMode) {
      return;
    }

    if (this.searchString) {
      let nodesToUpdate = new Set<tree.Node>();
      this.expandPathToNode(this.originalRootNodes, node.gongNode, nodesToUpdate);
      this.searchString = '';
      this.onSearchChange();

      // for (let gongNode of nodesToUpdate) {
      //   this.gongtreeNodeService.updateFront(gongNode, this.Name).subscribe(
      //     () => {
      //       // console.log("updated", gongNode.Name)
      //     }
      //   )
      // }
    }

    if (node.gongNode.IsNodeClickable) {
      this.gongtreeNodeService.updateFront(node.gongNode, this.Name).subscribe(
        gongtreeNode => {
          // Success
        }
      )
    }
  }

  getNodeBackgroundColor(node: FlatNode): string {
    if (node.gongNode) {
      if (node.gongNode.BackgroundColor != "") {
        return node.gongNode.BackgroundColor
      } else {
        return ''
      }
    }
    return ''
  }

  getStyle(node: FlatNode): { 'font-style': string } {
    if (node.gongNode.FontStyle == tree.FontStyleEnum.ITALIC) {
      return {
        'font-style': 'italic',
      }
    } else {
      return {
        'font-style': 'normal',
      }
    }
  }
}